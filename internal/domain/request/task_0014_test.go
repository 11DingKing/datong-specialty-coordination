package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0014(t *testing.T) {
 r:=request.Request{ID:"0014",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 原料申领 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("枸杞 原料申领 changed state version=%d",r.Version) }
}
