# ADR-0012: Garage S3-compatible object storage with presigned URLs

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Resumes, avatars, company images, chat attachments and video CVs need durable object storage that can be self-hosted on a VPS. The proposal names Garage.

## Decision
- **Garage v2** provides the S3 API. The buckets are `findme-resumes`, `findme-media`, `findme-chat` and `findme-video`, and all are private.
- Services use the AWS SDK for Go v2 S3 client (`go-kit/s3x`) with path-style addressing.
- Uploads go through a **presigned PUT** after the type and size are validated. The server then confirms the upload with `HEAD` and a magic-byte check. Downloads use a **short-lived presigned GET**, issued after an ownership check.
- Only the owning service writes to its key prefix: `<service>/<entity>/<uuid>`.

## Consequences
Large files never pass through the Go services, and any S3-compatible store works (cloud S3 later). Integration tests run Garage itself through `go-kit/testkit` (amended 2026-11-07: MinIO images are no longer publicly pullable; owner approved Garage).
