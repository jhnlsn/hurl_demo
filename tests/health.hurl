GET http://localhost:8080/health
HTTP 200
Content-Type: application/json
X-Content-Type-Options: nosniff
[Asserts]
jsonpath "$.status" == "ok"
