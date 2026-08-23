package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0022(t *testing.T) {
 r:=request.Request{ID:"0022",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 供应登记 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("药茶 供应登记 changed state version=%d",r.Version) }
}
