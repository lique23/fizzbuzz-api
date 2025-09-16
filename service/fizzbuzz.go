package service

import "fmt"

func GenerateFizzBuzz(int1, int2, limit int, str1, str2 string) []string {
	result := make([]string, limit)
	for i := 1; i <= limit; i++ {
		switch {
		case i%int1 == 0 && i%int2 == 0:
			result[i-1] = str1 + str2
		case i%int1 == 0:
			result[i-1] = str1
		case i%int2 == 0:
			result[i-1] = str2
		default:
			result[i-1] = fmt.Sprint(i)
		}
	}
	return result
}

func GenerateFizzBuzzConcurrent(int1, int2, limit int, str1, str2 string) []string {
	result := make([]string, limit)
	chunkSize := 100_000
	done := make(chan struct{})

	for start := 1; start <= limit; start += chunkSize {
		end := start + chunkSize - 1
		if end > limit {
			end = limit
		}

		go func(s, e int) {
			for i := s; i <= e; i++ {
				switch {
				case i%int1 == 0 && i%int2 == 0:
					result[i-1] = str1 + str2
				case i%int1 == 0:
					result[i-1] = str1
				case i%int2 == 0:
					result[i-1] = str2
				default:
					result[i-1] = fmt.Sprint(i)
				}
			}
			done <- struct{}{}
		}(start, end)
	}

	numChunks := (limit + chunkSize - 1) / chunkSize
	for i := 0; i < numChunks; i++ {
		<-done
	}

	return result
}
