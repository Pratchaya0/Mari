# Product Scope: Digital Crypto Wallet

## Vision
Deliver a user-friendly, secure mobile wallet that lets customers hold, send, and receive digital assets through QR codes, while authenticating with email-based flows tailored for fast onboarding.

## Target Users
- Retail crypto newcomers who prefer guided setup and simple flows.
- Existing crypto users seeking a unified mobile experience with QR payments.
- Merchants needing fast QR payments integrated with their accounting systems.

## Supported Assets (Phase 1)
- Custodial Ethereum wallet with ERC-20 stablecoin support (USDC, USDT).
- Non-custodial capability for Ethereum mainnet keys retained client-side.
- Roadmap: Bitcoin (custodial) and additional EVM chains (Polygon, BSC).

## Account & Onboarding
- Email-based registration using magic link/OTP.
- Optional password + MFA (TOTP) upgrade for high-value accounts.
- KYC Tier 1: basic identity details; Tier 2: document verification (phase 2).
- Wallet backup options: encrypted recovery kit via email + local secure storage.

## Core Features (Phase 1)
- Secure login/logout, session management, device binding.
- Wallet dashboard showing balances and latest transactions.
- Send funds: enter amount, scan QR, confirm transaction, track status.
- Receive funds: generate QR with address/amount/memo.
- Transaction history with filters and status updates.
- Push/email notifications on incoming/outgoing transactions.
- Wallet dashboard aggregates balances across custodial/non-custodial accounts.

## Operational Constraints
- Regional launch: Thailand + SEA sandbox; compliance with local MAS/SEC rules via consultation.
- Daily transaction limits configurable per KYC tier.
- Custodial balances backed by segregated cold storage with daily settlement.

## Success Metrics
- Onboarding completion rate (>70% of starts).
- 99.5% backend uptime (SLA).
- <10 sec average transaction submission time (network dependent).
- <1% failed transaction rate due to app errors.

## Out of Scope (Initial MVP)
- Direct fiat on/off ramp.
- NFT support.
- DeFi integrations beyond basic transfers.
- Desktop/web experience.

