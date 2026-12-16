package decotime_test

import (
	"fmt"
	"testing"
	"time"

	. "okxTrance/internal/decotime"
)

func TestStartOfMonth(t *testing.T) {
    actual := StartOfMonth(time.Now())
	fmt.Println(actual)
}

func TestRecentDay(t *testing.T) {
	recentdate := RecentDay(1)
	fmt.Println(recentdate)
	recentdate = RecentDay(7)
	fmt.Println(recentdate)
	recentdate = RecentDay(30)
	fmt.Println(recentdate)
}
