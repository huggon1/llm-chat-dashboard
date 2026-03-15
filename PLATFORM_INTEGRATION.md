# Platform Integration Guide

This project now treats each LLM web app as a platform adapter.

Current first-party targets:

- `chatgpt`
- `claude`
- `gemini`

## Adapter contract

Each adapter lives under `extension/src/platforms/` and should implement:

- `match(location)`: identify whether the current page belongs to the platform
- `extractConversationMeta(document, location)`: return conversation id and title
- `extractTurn(document, location)`: optionally return the latest turn
- `extractMessages(document, location)`: optionally return a snapshot of messages
- `normalizeModel(model)`: normalize platform-specific model labels into a stable slug

## Expansion checklist

When adding a new platform:

1. Add host permissions and content-script matches in `extension/manifest.json`
2. Create a new adapter file in `extension/src/platforms/`
3. Register it in `extension/src/platforms/registry.ts`
4. Confirm a stable source for:
   - conversation id
   - title
   - user messages
   - assistant messages
   - model label
5. Validate that duplicate snapshots do not resend endlessly
6. Confirm backend ingestion stores the new platform name correctly
7. Add the platform to frontend filter options
8. Run an end-to-end capture test with the backend offline, then online again

## Recommended verification flow

1. Open the target web app with the extension loaded
2. Send a short prompt and wait for the assistant reply
3. Check the extension popup for a `pending` then `sent` transition
4. Stop the backend and send another prompt
5. Confirm the popup shows `failed` or `pending`
6. Restart the backend and trigger retry
7. Confirm the conversation appears in the dashboard
