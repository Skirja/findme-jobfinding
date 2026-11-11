#!/bin/sh
# Bootstraps the single-node dev Garage cluster through the admin API v2:
# assigns the node layout, imports the dev S3 key and creates the private
# buckets from ADR-0012 with read/write access for that key. Browsers upload
# with presigned PUTs and read with presigned GETs (ADR-0012), so the
# buckets they touch get a CORS rule for the web origins in
# FINDME_S3_CORS_ORIGINS and a lifecycle rule that expires unconfirmed
# uploads (S2). Idempotent.
set -eu

ADMIN="${GARAGE_ADMIN_URL:-http://garage:3903}"
AUTH="Authorization: Bearer ${GARAGE_ADMIN_TOKEN}"
BUCKETS="findme-resumes findme-media findme-chat findme-video"

api() { # method path [json]
  if [ $# -ge 3 ]; then
    curl -fsS -X "$1" -H "$AUTH" -H 'Content-Type: application/json' -d "$3" "$ADMIN$2"
  else
    curl -fsS -X "$1" -H "$AUTH" "$ADMIN$2"
  fi
}

echo "waiting for garage admin API"
i=0
until curl -fsS "$ADMIN/health" >/dev/null 2>&1 || curl -fsS -H "$AUTH" "$ADMIN/v2/GetClusterStatus" >/dev/null 2>&1; do
  i=$((i + 1))
  [ "$i" -ge 60 ] && { echo "garage did not become reachable" >&2; exit 1; }
  sleep 1
done

layout=$(api GET /v2/GetClusterLayout)
if [ "$(echo "$layout" | jq '.roles | length')" -eq 0 ]; then
  node_id=$(api GET /v2/GetClusterStatus | jq -r '.nodes[0].id')
  echo "assigning layout to node ${node_id}"
  api POST /v2/UpdateClusterLayout \
    "{\"roles\":[{\"id\":\"${node_id}\",\"zone\":\"dc1\",\"capacity\":10737418240,\"tags\":[\"dev\"]}]}" >/dev/null
  version=$(echo "$layout" | jq '.version')
  api POST /v2/ApplyClusterLayout "{\"version\":$((version + 1))}" >/dev/null
else
  echo "layout already assigned"
fi

if api GET "/v2/GetKeyInfo?id=${FINDME_S3_ACCESS_KEY_ID}" >/dev/null 2>&1; then
  echo "key already present"
else
  echo "importing dev S3 key"
  api POST /v2/ImportKey \
    "{\"accessKeyId\":\"${FINDME_S3_ACCESS_KEY_ID}\",\"secretAccessKey\":\"${FINDME_S3_SECRET_ACCESS_KEY}\",\"name\":\"findme-dev\"}" >/dev/null
fi

for bucket in $BUCKETS; do
  if info=$(api GET "/v2/GetBucketInfo?globalAlias=${bucket}" 2>/dev/null); then
    echo "bucket ${bucket} exists"
  else
    echo "creating bucket ${bucket}"
    info=$(api POST /v2/CreateBucket "{\"globalAlias\":\"${bucket}\"}")
  fi
  bucket_id=$(echo "$info" | jq -r '.id')
  api POST /v2/AllowBucketKey \
    "{\"bucketId\":\"${bucket_id}\",\"accessKeyId\":\"${FINDME_S3_ACCESS_KEY_ID}\",\"permissions\":{\"read\":true,\"write\":true,\"owner\":true}}" >/dev/null
done

S3="${GARAGE_S3_URL:-http://garage:3900}"
ORIGINS="${FINDME_S3_CORS_ORIGINS:-http://localhost:5173 http://localhost:8080}"
rules=""
for origin in $ORIGINS; do
  rules="${rules}<AllowedOrigin>${origin}</AllowedOrigin>"
done
cors="<CORSConfiguration><CORSRule>${rules}<AllowedMethod>GET</AllowedMethod><AllowedMethod>PUT</AllowedMethod><AllowedHeader>*</AllowedHeader><ExposeHeader>ETag</ExposeHeader><MaxAgeSeconds>3600</MaxAgeSeconds></CORSRule></CORSConfiguration>"
md5=$(printf '%s' "$cors" | openssl dgst -md5 -binary | base64)
for bucket in findme-media findme-resumes findme-video findme-chat; do
  echo "setting CORS on ${bucket}"
  curl -fsS -X PUT --aws-sigv4 "aws:amz:garage:s3"     --user "${FINDME_S3_ACCESS_KEY_ID}:${FINDME_S3_SECRET_ACCESS_KEY}"     -H "Content-MD5: ${md5}" -H 'Content-Type: application/xml'     --data-binary "$cors" "${S3}/${bucket}?cors" >/dev/null
done

# Uploads land under user/upload/ (User, S2), job/upload/ (Job, S3) or
# chat/upload/ (Chat attachments, S11) until
# the service confirms and moves them; anything left there (abandoned or rejected uploads) expires after a
# day, so presigned uploads that are never confirmed do not pile up.
lifecycle="<LifecycleConfiguration><Rule><ID>expire-unconfirmed-uploads</ID><Status>Enabled</Status><Filter><Prefix>user/upload/</Prefix></Filter><Expiration><Days>1</Days></Expiration></Rule><Rule><ID>expire-unconfirmed-job-uploads</ID><Status>Enabled</Status><Filter><Prefix>job/upload/</Prefix></Filter><Expiration><Days>1</Days></Expiration></Rule><Rule><ID>expire-unconfirmed-chat-uploads</ID><Status>Enabled</Status><Filter><Prefix>chat/upload/</Prefix></Filter><Expiration><Days>1</Days></Expiration></Rule></LifecycleConfiguration>"
lmd5=$(printf '%s' "$lifecycle" | openssl dgst -md5 -binary | base64)
for bucket in findme-media findme-resumes findme-video findme-chat; do
  echo "setting lifecycle on ${bucket}"
  curl -fsS -X PUT --aws-sigv4 "aws:amz:garage:s3"     --user "${FINDME_S3_ACCESS_KEY_ID}:${FINDME_S3_SECRET_ACCESS_KEY}"     -H "Content-MD5: ${lmd5}" -H 'Content-Type: application/xml'     --data-binary "$lifecycle" "${S3}/${bucket}?lifecycle" >/dev/null
done

echo "garage bootstrap complete"
