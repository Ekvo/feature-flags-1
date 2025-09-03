```http request
curl -X PUT http://localhost:8000/flags/new_feature_enabled2/1 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "new_feature_enabled2",
    "enable": true,
    "data": {"threshold": 400, "timeout": "40s"},
    "active_from": "2025-04-05T10:00:00Z",
    "updated_at": "2025-04-05T10:00:00Z"
}'

# первый вариант
curl -X PUT http://localhost:8000/flags/new_feature_enabled2/1 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "new_feature_enabled2",
    "enable": true,
    "data": {"threshold": 400, "timeout": "40s"},
    "updated_at": "2025-04-05T10:00:00Z"
  }'


#bar req
curl -X PUT http://localhost:8000/flags/new_feature_enabled2/1 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "new_feature_enabled2",
    "enable": true,
    "data": {"threshold": 400, "timeout": "40s"},
    "updated_at": "2025-04-05T10:00:00Z",
    "x": 1
  }'
```