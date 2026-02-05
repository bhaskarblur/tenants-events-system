#!/bin/bash

# Fetch all tenants and format as JSON for mock events script

docker exec virallens-postgres psql -U postgres -d virallens -t -A -F',' -c \
"SELECT id, name, api_key FROM tenants" | \
awk -F',' '{print "{\"id\":\""$1"\",\"name\":\""$2"\",\"api_key\":\""$3"\"}"}'
