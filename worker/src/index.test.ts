import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  createWebhookRequest,
  parseEmailMessage,
  type EmailMessageInput,
  type WebhookPayload,
} from "./index.ts";

const WEBHOOK_SECRET = "cloudflare-webhook-secret";

describe("parseEmailMessage", () => {
  it("parses the envelope and MIME body", async () => {
    const rawEmail = [
      "From: Example <noreply@example.com>",
      "To: test1@kimandev.site",
      "Subject: Verify your account",
      "Message-ID: <message-1@example.com>",
      "Content-Type: text/plain; charset=utf-8",
      "",
      "Your verification code is 847291.",
    ].join("\r\n");
    const message: EmailMessageInput = {
      from: "noreply@example.com",
      to: "test1@kimandev.site",
      headers: new Headers({ "message-id": "<message-1@example.com>" }),
      raw: streamFromText(rawEmail),
    };

    const payload = await parseEmailMessage(message);

    assert.deepEqual(payload, {
      messageId: "<message-1@example.com>",
      recipient: "test1@kimandev.site",
      sender: "noreply@example.com",
      subject: "Verify your account",
      plainBody: "Your verification code is 847291.",
      htmlBody: "",
      attachmentCount: 0,
    });
  });
});

describe("createWebhookRequest", () => {
  it("signs the timestamp and exact JSON body", async () => {
    const payload: WebhookPayload = {
      messageId: "message-1",
      recipient: "test1@kimandev.site",
      sender: "noreply@example.com",
      subject: "Verify your account",
      plainBody: "Your verification code is 847291.",
      htmlBody: "",
      attachmentCount: 0,
    };
    const now = new Date("2026-11-18T12:00:00.000Z");

    const request = await createWebhookRequest(
      "https://mail-api.kimandev.site/webhooks/cloudflare/inbound",
      WEBHOOK_SECRET,
      payload,
      now,
    );

    const timestamp = request.headers.get("X-Verification-Timestamp");
    const signature = request.headers.get("X-Verification-Signature");
    const body = await request.text();
    assert.equal(timestamp, "1795003200");
    assert.notEqual(signature, null);
    assert.equal(await verifySignature(timestamp ?? "", signature ?? "", body), true);
  });
});

function streamFromText(value: string): ReadableStream<Uint8Array> {
  return new ReadableStream<Uint8Array>({
    start(controller: ReadableStreamDefaultController<Uint8Array>): void {
      controller.enqueue(new TextEncoder().encode(value));
      controller.close();
    },
  });
}

async function verifySignature(timestamp: string, signature: string, body: string): Promise<boolean> {
  const key = await crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(WEBHOOK_SECRET),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["verify"],
  );

  return crypto.subtle.verify(
    "HMAC",
    key,
    hexToBytes(signature),
    new TextEncoder().encode(`${timestamp}.${body}`),
  );
}

function hexToBytes(value: string): Uint8Array<ArrayBuffer> {
  const bytes = new Uint8Array(value.length / 2);
  for (let index = 0; index < bytes.length; index += 1) {
    bytes[index] = Number.parseInt(value.slice(index * 2, index * 2 + 2), 16);
  }
  return bytes;
}
