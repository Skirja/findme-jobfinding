import { z } from 'zod';

// The Content Security Policy forbids eval (NFR-208, ADR-0034). Zod would compile object
// parsers with `new Function` and probes for it while a schema is built; the probe alone is
// reported as a violation. This module runs before any route module builds its schemas.
z.config({ jitless: true });
