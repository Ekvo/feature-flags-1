```http request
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
curl -X PUT http://localhost:8000/flags/newFeatureBeta/1 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "data": {"threshold": 400, "timeout": "40s"},
    "updated_at": "2025-04-05T10:00:00Z",
    "x": 1
  }'

// создание 
curl -X POST http://localhost:8000/flags \
  -H "Content-Type: application/json" \
  -H "Accept: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "data": {"rollout": 0.5, "regions": ["us", "eu"]},
    "default_data": {"rollout": 0.1},
    "active_from": "2025-09-01T00:00:00Z",
    "created_user": "admin@example.com",
    "created_at": "2025-09-03T12:00:00Z"
  }'
  
//  обновление
curl -X PUT http://localhost:8000/flags/newFeatureBeta/1 \
  -H "Content-Type: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "data": {"threshold": 400, "timeout": "40s"},
    "active_from": "2025-04-05T10:00:00Z",
    "updated_at": "2025-04-05T10:00:00Z"
}'

#no err with updated_at
curl -X POST http://localhost:8000/flags \
  -H "Content-Type: application/json" \
  -H "Accept: application/json" \
  -d '{
    "flag_name": "newFeatureBeta",
    "enable": true,
    "data": {"rollout": 0.5, "regions": ["us", "eu"]},
    "default_data": {"rollout": 0.1},
    "active_from": "2025-09-01T00:00:00Z",
    "created_user": "admin@example.com",
    "created_at": "2025-09-03T12:00:00Z",
    "updated_at": "2025-09-03T12:00:00Z"
  }'
```

#curl slice string
#err
```http request
curl -X POST http://localhost:8000/flags/1 \
     -H "Content-Type: application/json" \
     -d '{
           "flag_names": ["newFeatureBeta", "alien", "newFeatureBeta3", " "]
         }'

#no err
curl -X POST http://localhost:8000/flags/1      -H "Content-Type: application/json"      -d '{
           "flag_names": ["newFeatureBeta", "alien", "newFeatureBeta3"]
         }'
```