package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0011(t *testing.T) {
 r:=request.Request{ID:"0011",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 合作社计划 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("玉米 合作社计划 changed state version=%d",r.Version) }
}
