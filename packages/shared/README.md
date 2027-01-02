# @estonia-ai-kit/shared

## Shared Utilities & Core Components

Battle-tested utilities, type definitions, and X-Road client implementations used across all Estonia AI Kit packages.

> [!NOTE]
> Part of the [Estonia AI Kit](https://github.com/tehtu/estonia-ai-kit) monorepo - The Digital Nation's AI Toolkit

### What's Inside

```typescript
// Type-safe API clients
import { XRoadClient, APIClient } from '@estonia-ai-kit/shared';

// Caching strategies
import { CacheManager, TTLCache } from '@estonia-ai-kit/shared/cache';

// Estonian-specific validators
import {
  validateRegistryCode,
  validatePersonalCode,
  validateIBAN,
  validateVATNumber,
} from '@estonia-ai-kit/shared/validators';

// X-Road utilities
import { buildSOAPEnvelope, parseXRoadResponse, signMessage } from '@estonia-ai-kit/shared/xroad';

// Data transformers
import { XMLToJSON, normalizeEstonianText, parseXBRL } from '@estonia-ai-kit/shared/transform';
```

### Core Components

| Component      | Purpose                    | Features                      |
| -------------- | -------------------------- | ----------------------------- |
| `XRoadClient`  | X-Road service consumption | mTLS, SOAP, async/await       |
| `CacheManager` | Response caching           | LRU, TTL, memory limits       |
| `RateLimiter`  | API throttling             | Token bucket, sliding window  |
| `RetryClient`  | Resilient requests         | Exponential backoff, jitter   |
| `Logger`       | Structured logging         | JSON, levels, correlation IDs |

### Estonian Validators

```typescript
// Registry code (8 digits)
validateRegistryCode('12345678'); // true

// Personal ID (11 digits with checksum)
validatePersonalCode('38001010000'); // true

// Estonian IBAN
validateIBAN('EE382200221020145685'); // true

// VAT number
validateVATNumber('EE100000000'); // true
```

### X-Road Integration

```typescript
const client = new XRoadClient({
  memberClass: 'COM',
  memberCode: '12345678',
  subsystemCode: 'AIKIT',
  certificate: fs.readFileSync('cert.pem'),
  privateKey: fs.readFileSync('key.pem'),
});

const response = await client.request({
  service: 'EMTA/TaxDebt/v1',
  body: { registryCode: '12345678' },
});
```

### Performance Utilities

```typescript
// Automatic retries with backoff
const resilient = withRetry(apiCall, {
  maxAttempts: 3,
  backoff: 'exponential',
  jitter: true,
});

// Rate limiting
const limited = withRateLimit(apiCall, {
  requests: 100,
  window: '1m',
});

// Response caching
const cached = withCache(apiCall, {
  ttl: '1h',
  key: (params) => `${params.type}:${params.id}`,
});
```

### Installation

```bash
bun add @estonia-ai-kit/shared
```

### 📦 Part of Estonia AI Kit

This package is part of the [Estonia AI Kit](https://github.com/tehtu/estonia-ai-kit) monorepo. For complete documentation, contributing guidelines, and additional tools, visit the main repository.

### ⚖️ License

This fork remains under the [GNU Affero General Public License v3.0](../../LICENSE). See [licensing, source and attribution](../../NOTICE.md) for the changes in this fork and the obligations for modified versions.

Copyright © 2025 [Stefano Amorelli](https://amorelli.tech). Subsequent contributions remain with their respective authors.

[Tehtu](https://tehtu.com) (OÜ HMB tech) maintains this fork. Contact [legal@tehtu.com](mailto:legal@tehtu.com) about licensing or [support@tehtu.app](mailto:support@tehtu.app) for help.
