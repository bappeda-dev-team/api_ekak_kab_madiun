package helper

import (
	"log"
)

func LogQuery(query string, args ...any) {
	log.Printf("[SQL] Query:\n%s", query)

	for i, arg := range args {
		log.Printf("[SQL] Arg[%d]: (%T) %v", i+1, arg, arg)
	}
}
