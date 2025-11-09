# QR Transaction Flow Specification

## Goals
- Allow users to share payment requests via QR codes (receive flow).
- Enable senders to scan QR codes and populate transaction details quickly.
- Support both custodial and non-custodial wallets with clear metadata and expiry.

## QR Payload Format
- Encoding: Base32 (lowercase) with checksum.
- Versioned payload to allow future extensions.

### Structure (Version 1)
| Field            | Type      | Description                                                 |
| ---------------- | --------- | ----------------------------------------------------------- |
| `v`              | uint8     | Payload version (fixed `1`).                               |
| `type`           | uint8     | `1` = pay request, `2` = address share.                    |
| `chain_id`       | uint32    | EVM chain ID (e.g., 1 for Ethereum mainnet).               |
| `address`        | bytes     | 20-byte receiver address.                                  |
| `amount`         | uint128   | Optional amount in wei (0 = unspecified).                  |
| `token_contract` | bytes     | Optional ERC-20 contract (20 bytes, zeroed if native).     |
| `memo_len`       | uint8     | Memo length (0-64).                                         |
| `memo`           | bytes     | UTF-8 description.                                         |
| `expires_at`     | uint64    | Unix timestamp (seconds) for expiration (0 = never).       |
| `checksum`       | uint32    | CRC32 of preceding bytes.                                  |

### Payload Example
```
v=1&type=1&chain=1&addr=0xabc...&amount=1000000000000000000&token=0x0&m=coffee&exp=1735689600
```
Encoded using packed binary -> CRC -> Base32 string for QR.

## REST API Contract

### `POST /qr/payment`
- **Purpose:** Generate QR payload and metadata for receiving funds.
- **Request Body:**
  ```json
  {
    "chain_id": 1,
    "address": "0x123...",
    "amount": "10000000000000000",
    "token_contract": "0x0000000000000000000000000000000000000000",
    "memo": "Lunch",
    "expires_at": "2025-01-01T10:00:00Z"
  }
  ```
- **Response:**
  ```json
  {
    "payload": "b32encodedstring",
    "qr_image": "data:image/png;base64,...",
    "expires_at": "2025-01-01T10:00:00Z"
  }
  ```
- **Notes:** `qr_image` optional in MVP; frontend can render locally.

### `POST /qr/decode`
- **Purpose:** Decode scanned payload and return structured data.
- **Request Body:**
  ```json
  {
    "payload": "b32encodedstring"
  }
  ```
- **Response:**
  ```json
  {
    "type": "payment_request",
    "chain_id": 1,
    "address": "0x123...",
    "amount": "10000000000000000",
    "token_contract": "0x0000000000000000000000000000000000000000",
    "memo": "Lunch",
    "expires_at": "2025-01-01T10:00:00Z",
    "expired": false
  }
  ```

## Backend Components
- `qr` package responsible for payload encoding/decoding and checksum validation.
- `qr.Service`:
  - `GeneratePayment(ctx, req)` -> returns payload & metadata, persists request ID (custodial) if needed.
  - `Decode(ctx, payload)` -> returns struct, validates checksum & expiry.
- Tokenization (optional): short-lived ID referencing stored request for privacy.

## Mobile Integration
- **Receive Screen:** Calls `POST /qr/payment`, shows QR, shares link.
- **Send Screen:** On scan, calls `POST /qr/decode` (or decode locally once library available), pre-fills amount/address, prompts confirmation.
- Offline fallback: implement local decoder using shared spec (future library).

## Security Considerations
- Signed payloads for custodial accounts to prevent tampering (phase 2).
- Enforce max memo length, sanitize user-provided text.
- Rate limit QR generation to avoid abuse.
- Validate `expires_at` against sensible window (e.g., max 7 days).

## Next Implementation Steps
1. Implement `internal/qr` package with encode/decode + unit tests.
2. Add QR handlers under `/qr` namespace in HTTP router.
3. Update mobile flows to integrate API endpoints and rendering.

