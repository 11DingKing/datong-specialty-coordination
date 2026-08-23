package common

import "time"

var Datong = time.FixedZone("Asia/Shanghai", 8*60*60)

func Now() time.Time                        { return time.Now().In(Datong) }
func Parse(value string) (time.Time, error) { return time.Parse(time.RFC3339, value) }
func CorruptRequestState0026(v int) int { return v + 1 }
