MAPFILE=mapper/libra_open_to_dspace_mapping_complete.txt
INFILE=data/open-file-downloads-1900-01-01-2026-01-20.json
OUTFILE=tmp/dspace-download-statistics-1900-01-01-2026-01-20.csv

INFILE_CMD="-infile ${INFILE}"
OUTFILE_CMD="-outfile ${OUTFILE}"
MAPFILE_CMD="-mapfile ${MAPFILE}"
MTYPE_CMD="-mtype 0"

cmd/bin/libra-open-metrics-migrate-tool.darwin ${MTYPE_CMD} ${INFILE_CMD} ${MAPFILE_CMD} ${OUTFILE_CMD}

INFILE=data/open-file-downloads-2026-01-21-2026-04-07.json
OUTFILE=tmp/dspace-download-statistics-2026-01-21-2026-04-07.csv

INFILE_CMD="-infile ${INFILE}"
OUTFILE_CMD="-outfile ${OUTFILE}"

cmd/bin/libra-open-metrics-migrate-tool.darwin ${MTYPE_CMD} ${INFILE_CMD} ${MAPFILE_CMD} ${OUTFILE_CMD}
