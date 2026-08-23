# Bug reproduction

## Environment

- Go: go1.26.2
- Target: `GET /v1/incidents/{id}` and `GET /v1/incidents/{id}/summary`

## Steps

1. Create a rescue incident.
2. Assign the incident to an available responder.
3. Close the incident.
4. Request the incident detail or handover summary.

## Actual result

The handler can retain HTTP 200 while JSON encoding stops before producing a decodable response body. Consumers see an empty or invalid JSON response.

## Expected result

Both read endpoints produce a complete, valid JSON payload for a completed incident.
