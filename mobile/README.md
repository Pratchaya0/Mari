# Mobile (React Native + Expo)

## Overview
React Native application delivering the Mari Wallet experience with QR payment flows, email-based authentication, and real-time wallet insights.

## Project Structure
- `src/App.tsx`: entrypoint bootstrapping navigation and status bar.
- `src/navigation`: stack navigator definitions.
- `src/screens`: onboarding, auth, and dashboard screens.
- `src/components`: shared UI and form components.
- `src/theme`: design tokens and styling utilities.
- `assets`: icons, splash screens, illustrations (placeholders).

## Prerequisites
- Node.js 18+
- `pnpm` or `yarn` (preferred) or npm
- Expo CLI (`npm install -g expo-cli`)

## Setup
```bash
cd mobile
pnpm install
pnpm start
```

## Next Steps
- Add secure storage for auth tokens (Expo SecureStore).
- Implement API client (REST + future GraphQL).
- Integrate camera + QR scanning.
- Flesh out dashboard cards, transaction list, and send/receive flows.

