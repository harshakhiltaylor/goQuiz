package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"time"
)

type problem struct {
	q string
	a string
}

func parseProblem(lines [][]string) []problem {

	r := make([]problem, len(lines)-1)
	for i := 1; i < len(lines); i++ {
		r[i-1] = problem{q: lines[i][0], a: lines[i][1]}
	}
	return r
}

func problemPuller(fileName string) ([]problem, error) {
	if fObj, err := os.Open(fileName); err == nil {
		defer fObj.Close()

		csvR := csv.NewReader(fObj)
		if cLines, err := csvR.ReadAll(); err == nil {
			return parseProblem(cLines), nil
		} else {
			return nil, fmt.Errorf("Error reading CSV data from %s: %v", fileName, err)
		}
	} else {
		return nil, fmt.Errorf("Error opening file %s: %v", fileName, err)
	}
}

func exit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}

func main() {
	fName := flag.String("f", "quiz.csv", "path of the csv file")
	timer := flag.Int("t", 30, "time for the quiz")
	flag.Parse()

	problems, err := problemPuller(*fName)
	if err != nil {
		exit(fmt.Sprintf("Something went wrong: %s", err.Error()))
	}

	correctAns := 0
	tObj := time.NewTimer(time.Duration(*timer) * time.Second)
	ansC := make(chan string)

problemLoop:
	for i, p := range problems {
		fmt.Printf("Problem %d: %s = ", i+1, p.q)

		go func(ansChan chan<- string) {
			var answer string
			fmt.Scanln(&answer)
			ansChan <- answer
		}(ansC)

		select {
		case <-tObj.C:
			fmt.Println()
			break problemLoop
		case iAns := <-ansC:
			if iAns == p.a {
				correctAns++
			}
		}
	}

	fmt.Printf("Your result is %d out of %d\n", correctAns, len(problems))

	fmt.Println("Press enter to exit")
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
}
