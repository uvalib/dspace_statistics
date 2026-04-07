# production
SOLR_URL=http://10.130.110.94:8983/solr/statistics

# staging
#SOLR_URL=http://10.130.109.84:8983/solr/statistics

PAYLOAD="<delete><query>userAgent:\"Imported from legacy system\"</query></delete>"

SOLR_QUERY="${SOLR_URL}/update?commit=true"
curl -X POST ${SOLR_QUERY} -H "Content-Type: text/xml" --data-binary "${PAYLOAD}"
