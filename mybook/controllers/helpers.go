package controllers

import "strconv"

func ToString(number uint) string {
	return strconv.FormatUint(uint64(number), 10)
}
