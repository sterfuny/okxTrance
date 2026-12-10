package decotime

import (
	"fmt"
	"testing"
	"time"
)

func TestStartOfMonth(t *testing.T) {
    actual := StartOfMonth(time.Now())
	fmt.Println(actual)
}
