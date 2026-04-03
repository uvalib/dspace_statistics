#! /usr/local/bin/bash
# 
#

#set -x

# check command line use
if [ $# -ne 3 ]; then
   echo "use: $(basename $0) <infile> <outfile> <map>"
   exit 1
fi

# for clarify
INFILE=$1
shift
OUTFILE=$1
shift
MAP=$1
shift

declare -A arr

echo -n "Loading mappings... "

while read -r line; do

   if [ -n "${line}" ]; then

      strip=$(echo ${line} | tr -d '\r')

      handle=$(echo ${strip} | awk -F, '{print $1}' | tr '/' '-')
      uid=$(echo ${strip} | awk -F, '{print $2}')
      
      #echo "[${handle}] [${uid}]"

      arr[${handle}]=${uid}
   fi

done < ${MAP}

echo "done"

while read -r line; do

   if [ -n "${line}" ]; then

      strip=$(echo ${line} | tr -d '\r')

      libraid=$(echo ${strip} | awk '{print $1}')
      handle=$(echo ${strip} | awk '{print $2}' | tr '/' '-')

      m=${arr[${handle}]}

      if [ -z "${m}" ]; then
         echo "ERROR: no mapping for ${libraid} / ${handle}"
      else
         printf "%s %s\n" ${libraid} ${m} >> ${OUTFILE}
      fi

   fi

done < ${INFILE}
