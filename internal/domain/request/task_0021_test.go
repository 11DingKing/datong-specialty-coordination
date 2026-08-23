package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0021(t *testing.T) {
 r:=request.Request{ID:"0021",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 跨区调货 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("小杂粮 跨区调货 changed state version=%d",r.Version) }
}
