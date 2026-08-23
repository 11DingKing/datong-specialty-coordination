package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0030(t *testing.T) {
 r:=request.Request{ID:"0030",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 采购撤销 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("苦荞 采购撤销 changed state version=%d",r.Version) }
}
