package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0010(t *testing.T) {
 r:=request.Request{ID:"0010",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 入库单 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("黄花 入库单 changed state version=%d",r.Version) }
}
