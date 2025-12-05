package split

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func SplitString() {
	inputLine := ""

	file, err := os.Open("input-challenge2.txt")

	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		inputLine = scanner.Text()
	}

	// inputString := "11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124"

	inputArray := strings.Split(inputLine, ",")

	var totalDuplicateResult []int

	for _, v := range inputArray {
		input, err := SplitStringToNumber(v)
		if err != nil {
			log.Fatal(err)
		}

		// compare the two are of same length
		for i := 0; i < len(input); i += 2 {
			duplicate := runRangeCheckForDuplicate(input[i], input[i+1])
			totalDuplicateResult = append(totalDuplicateResult, duplicate...)
		}

		sum := 0
		for _, v := range totalDuplicateResult {
			sum += v
		}

		fmt.Println(sum)
	}
}

// Return the int pairs based on input string
// format of input is like 78-123
func SplitStringToNumber(input string) ([]int, error) {

	if input == "" {
		return nil, errors.New("string cannot be empty")
	}

	s := strings.Split(input, "-")
	if len(s) != 2 {
		return nil, errors.New("not 2 result")
	}

	var result []int

	for _, v := range s {
		number, err := strconv.Atoi(v)

		if err != nil {
			return nil, errors.New("could not convert string to int")
		}

		result = append(result, number)
	}

	return result, nil
}

func runRangeCheckForDuplicate(rangeStart int, rangeEnd int) []int {
	var duplicateNumberList []int

	for i := rangeStart; i <= rangeEnd; i++ {
		if len(strconv.Itoa(i))%2 != 0 {
			continue
		}

		lhs, rhs := splitWholeNumberToHalf(i)
		if lhs == rhs {
			duplicateNumberList = append(duplicateNumberList, i)
		}
	}

	return duplicateNumberList
}

func splitWholeNumberToHalf(input int) (int, int) {
	inputAsString := strconv.Itoa(input)
	lengthOfString := len(inputAsString)
	halfLength := lengthOfString / 2
	leftNumber, _ := strconv.Atoi(inputAsString[0:halfLength])
	rightNumber, _ := strconv.Atoi(inputAsString[halfLength:lengthOfString])

	return leftNumber, rightNumber
}
