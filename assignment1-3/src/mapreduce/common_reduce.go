package mapreduce

import (
	"encoding/json"
	"io"
	"os"
	"sort"
)

func doReduce(
	jobName string,
	reduceTaskNumber int,
	nMap int,
	reduceF func(key string, values []string) string,
) {
	var pairs []KeyValue

	for m := 0; m < nMap; m++ {
		file, err := os.Open(reduceName(jobName, m, reduceTaskNumber))
		checkError(err)

		decoder := json.NewDecoder(file)

		for {
			var kv KeyValue
			err := decoder.Decode(&kv)

			if err == io.EOF {
				break
			}
			checkError(err)

			pairs = append(pairs, kv)
		}

		checkError(file.Close())
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Key < pairs[j].Key
	})

	out, err := os.Create(mergeName(jobName, reduceTaskNumber))
	checkError(err)

	encoder := json.NewEncoder(out)

	for i := 0; i < len(pairs); {
		key := pairs[i].Key
		var values []string

		for i < len(pairs) && pairs[i].Key == key {
			values = append(values, pairs[i].Value)
			i++
		}

		kv := KeyValue{
			Key:   key,
			Value: reduceF(key, values),
		}

		checkError(encoder.Encode(&kv))
	}

	checkError(out.Close())
}
