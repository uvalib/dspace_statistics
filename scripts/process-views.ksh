
INFILE=data/open-work-views-1900-01-01-2026-01-20.json
OUTFILE=tmp/dspace-view-statistics-1900-01-01-2026-01-20.csv
MAPFILE=mapper/libra-dspace-production-work-mappings.txt

INFILE_CMD="-infile ${INFILE}"
OUTFILE_CMD="-outfile ${OUTFILE}"
MAPFILE_CMD="-mapfile ${MAPFILE}"
MTYPE_CMD="-mtype 2"

cmd/bin/libra-open-metrics-migrate-tool.darwin ${MTYPE_CMD} ${INFILE_CMD} ${MAPFILE_CMD} ${OUTFILE_CMD}
