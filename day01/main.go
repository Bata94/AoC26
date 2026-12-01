package main

import (
	"fmt"
	"slices"
	"sort"

	filehandler "github.com/bata94/aoc26/file_handler"
)

const (
	PATH_DATA_EXAMPLE = "day01/dataExample.txt"
	PATH_DATA_1       = "day01/data1.txt"
)

type Container struct {
	ID  int
	Occ int
}

type Containers []Container

func (c *Containers) Add(container Container) {
	*c = append(*c, container)
}

func (c Containers) Increment(i int) {
	c[i].Occ += 1
}

func main() {
	nums := filehandler.MustReadInts(PATH_DATA_1)
	cLs := Containers{}

	for _, n := range nums {
		cFound := slices.IndexFunc(cLs, func(c Container) bool {
			return c.ID == n
		})

		if cFound >= 0 {
			cLs.Increment(cFound)
		} else {
			cLs.Add(Container{ID: n, Occ: 1})
		}
	}

	sort.Slice(cLs, func(x, y int) bool {
		return cLs[x].Occ > cLs[y].Occ
	})

	fmt.Println("Sorted List: ", cLs)
	fmt.Println("Mulitplied most common: ", cLs[0].ID*cLs[1].ID*cLs[2].ID)
	slices.Reverse(cLs)
	fmt.Println("Mulitplied least common: ", cLs[0].ID*cLs[1].ID*cLs[2].ID)
}
