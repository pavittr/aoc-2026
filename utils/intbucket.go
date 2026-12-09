package utils

import (
	"strconv"
	"strings"
)

type IntBucket struct {
	Key   int
	Value int
}

type IntBucketList []IntBucket

func (b IntBucketList) Len() int           { return len(b) }
func (b IntBucketList) Less(i, j int) bool { return b[i].Value < b[j].Value }
func (b IntBucketList) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

func (b IntBucketList) ElementIndex(key int) int {
	for i, bucket := range b {
		if bucket.Key == key {
			return i
		}
	}
	return -1
}

func MakeIntBucketList(data string) IntBucketList {

	parts := strings.Split(data, "\n")

	returnList := IntBucketList{}

	for _, part := range parts {
		if num, err := strconv.Atoi(strings.TrimSpace(part)); err != nil {
			panic("bad nunber " + part)
		} else {
			bucketIndex := returnList.ElementIndex(num)
			if bucketIndex < 0 {
				returnList = append(returnList, IntBucket{Key: num, Value: 1})
			} else {
				returnList[bucketIndex].Value++
			}
		}

	}
	return returnList

}
