package mapreduce

import (
	"encoding/json"
	"hash/fnv"
	"log"
	"os"
)

// doMap does the job of a map worker: it reads one of the input files
// (inFile), calls the user-defined map function (mapF) for that file's
// contents, and partitions the output into nReduce intermediate files.
func doMap(
	jobName string,
	mapTaskNumber int,
	inFile string,
	nReduce int,
	mapF func(file string, contents string) []KeyValue,
) {
	if nReduce <= 0 {
		log.Fatal("nReduce must be greater than zero")
	}

	contents, err := os.ReadFile(inFile)
	checkError(err)

	keyValues := mapF(inFile, string(contents))

	files := make([]*os.File, nReduce)
	encoders := make([]*json.Encoder, nReduce)

	for r := 0; r < nReduce; r++ {
		files[r], err = os.Create(reduceName(jobName, mapTaskNumber, r))
		checkError(err)
		encoders[r] = json.NewEncoder(files[r])
	}

	for _, kv := range keyValues {
		reduceTask := int(ihash(kv.Key) % uint32(nReduce))
		checkError(encoders[reduceTask].Encode(&kv))
	}

	for _, file := range files {
		checkError(file.Close())
	}
}

func ihash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}
