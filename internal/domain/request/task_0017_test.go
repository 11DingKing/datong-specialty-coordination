package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0017(t *testing.T) {
 r:=request.Request{ID:"0017",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 库存转运 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("绿豆 库存转运 changed state version=%d",r.Version) }
}
