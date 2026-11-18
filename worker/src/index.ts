import PostalMime from "postal-mime";
import type { Attachment } from "postal-mime";

const MAX_INLINE_IMAGE_BYTES = 768 * 1024;
const INLINE_IMAGE_TYPES = new Set(["image/avif", "image/gif", "image/jpeg", "image/png", "image/webp"]);

interface Env {
  readonly WEBHOOK_SECRET: string;
  readonly WEBHOOK_URL: string;
}

export interface EmailMessageInput {
  readonly from: string;
  readonly headers: Headers;
  readonly raw: ReadableStream<Uint8Array>;
  readonly to: string;
}

export interface WebhookPayload {
  readonly messageId: string;
  readonly plainBody: string;
  readonly htmlBody: string;
  readonly recipient: string;
  readonly sender: string;
  readonly subject: string;
  readonly attachmentCount: number;
}

class WebhookDeliveryError extends Error {
  constructor(status: number) {
    super(`webhook delivery failed with status ${status}`);
    this.name = "WebhookDeliveryError";
  }
}

export default {
  async email(message: ForwardableEmailMessage, env: Env): Promise<void> {
    const payload = await parseEmailMessage(message);
    const request = await createWebhookRequest(env.WEBHOOK_URL, env.WEBHOOK_SECRET, payload, new Date());
    const response = await fetch(request);
    if (!response.ok) {
      throw new WebhookDeliveryError(response.status);
    }
  },
} satisfies ExportedHandler<Env>;

export async function parseEmailMessage(message: EmailMessageInput): Promise<WebhookPayload> {
  const rawEmail = await new Response(message.raw).arrayBuffer();
  const parsed = await PostalMime.parse(rawEmail);
  const messageId = message.headers.get("message-id") ?? `cloudflare-${await sha256Hex(rawEmail)}`;

  const htmlBody = parsed.html?.trim() ?? "";

  return {
    messageId,
    recipient: message.to.toLowerCase(),
    sender: message.from,
    subject: parsed.subject ?? "",
    plainBody: parsed.text?.trim() || htmlToText(parsed.html ?? ""),
    htmlBody: addInlineImages(htmlBody, parsed.attachments),
    attachmentCount: countStandaloneAttachments(parsed.attachments),
  };
}

function countStandaloneAttachments(attachments: readonly Attachment[]): number {
  return attachments.filter((attachment: Attachment): boolean => !attachment.related).length;
}

function addInlineImages(html: string, attachments: readonly Attachment[]): string {
  if (!html) {
    return html;
  }

  const inlineImages = new Map<string, string>();
  let includedBytes = 0;
  for (const attachment of attachments) {
    const contentId = normalizeContentId(attachment.contentId);
    const contentType = attachment.mimeType.toLowerCase();
    const content = attachmentBytes(attachment.content);
    if (!attachment.related || !contentId || !INLINE_IMAGE_TYPES.has(contentType)) {
      continue;
    }
    if (includedBytes + content.byteLength > MAX_INLINE_IMAGE_BYTES) {
      continue;
    }

    includedBytes += content.byteLength;
    inlineImages.set(contentId, `data:${contentType};base64,${bytesToBase64(content)}`);
  }

  return html.replace(/cid:([^\s"'<>\)]+)/gi, (reference: string, rawContentId: string): string => {
    const contentId = normalizeContentId(decodeContentId(rawContentId));
    return inlineImages.get(contentId) ?? reference;
  });
}

function normalizeContentId(contentId: string | undefined): string {
  return (contentId ?? "").replace(/^<|>$/g, "").trim().toLowerCase();
}

function decodeContentId(contentId: string): string {
  try {
    return decodeURIComponent(contentId);
  } catch {
    return contentId;
  }
}

function attachmentBytes(content: Attachment["content"]): Uint8Array {
  if (content instanceof ArrayBuffer) {
    return new Uint8Array(content);
  }
  if (content instanceof Uint8Array) {
    return content;
  }
  return new Uint8Array();
}

function bytesToBase64(bytes: Uint8Array): string {
  const chunkSize = 0x8000;
  let binary = "";
  for (let offset = 0; offset < bytes.length; offset += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunkSize));
  }
  return btoa(binary);
}

function htmlToText(html: string): string {
  return html
    .replace(/<\/(?:div|p|br|li|tr|h[1-6])\s*>/gi, "\n")
    .replace(/<[^>]*>/g, " ")
    .replace(/&nbsp;/gi, " ")
    .replace(/&amp;/gi, "&")
    .replace(/&lt;/gi, "<")
    .replace(/&gt;/gi, ">")
    .replace(/&quot;/gi, '"')
    .replace(/&#39;/gi, "'")
    .replace(/[ \t]+/g, " ")
    .replace(/\n\s+/g, "\n")
    .trim();
}

export async function createWebhookRequest(
  webhookUrl: string,
  webhookSecret: string,
  payload: WebhookPayload,
  now: Date,
): Promise<Request> {
  const body = JSON.stringify(payload);
  const timestamp = Math.floor(now.getTime() / 1000).toString();
  const signature = await sign(`${timestamp}.${body}`, webhookSecret);

  return new Request(webhookUrl, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Verification-Signature": signature,
      "X-Verification-Timestamp": timestamp,
    },
    body,
  });
}

async function sign(value: string, secret: string): Promise<string> {
  const key = await crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const signature = await crypto.subtle.sign("HMAC", key, new TextEncoder().encode(value));

  return bytesToHex(new Uint8Array(signature));
}

async function sha256Hex(value: ArrayBuffer): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", value);
  return bytesToHex(new Uint8Array(digest));
}

function bytesToHex(bytes: Uint8Array): string {
  return Array.from(bytes, (byte: number): string => byte.toString(16).padStart(2, "0")).join("");
}
