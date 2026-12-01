package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	PATH_DATA_EXAMPLE = "day01/dataExample.txt"
	PATH_DATA_1 = "day01/data1.txt"
)

type Container struct {
	ID int
	Occ int
}

func main() {
	file, err := os.Open(PATH_DATA_1)
	if err != nil {
		panic(err)
	}

	defer file.Close()
	scanner := bufio.NewReader(file)

	cLs := []Container{}
	if err != nil {
		fmt.Println(err)
		panic(err)
	}

	for {
		l, err := scanner.ReadString('\n')
		if err == io.EOF {
				if len(l) != 0 {
						fmt.Print(l) // Print last line if not empty
				}
				break
		}
		if err != nil {
				panic(err)
		}

		n, err := strconv.Atoi(strings.TrimSuffix(l, "\n"))
		if err != nil {
			panic(err)
		}

		if cLs == nil {
			cLs = append(cLs, Container{ID: n, Occ: 1})
		} else {
			cFound := -1
			for i, c := range(cLs) {
				if c.ID == n {
					cFound = i
					break
				}
			}

			if cFound >=0 {
				cLs[cFound].Occ += 1
			} else {
				cLs = append(cLs, Container{ID: n, Occ: 1})
			}
		}
	}

	sort.Slice(cLs, func(x, y int) bool {
		if cLs[x].Occ > cLs[y].Occ {
			return true
		} else {
			return false
		}
	})

	fmt.Println("Sorted List: ", cLs)
	fmt.Println("Mulitplied most common: ", cLs[0].ID*cLs[1].ID*cLs[2].ID)
	slices.Reverse(cLs)
	fmt.Println("Mulitplied least common: ", cLs[0].ID*cLs[1].ID*cLs[2].ID)
}
