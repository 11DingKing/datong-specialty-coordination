package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0004(t *testing.T) {
 r:=request.Request{ID:"0004",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 加工批次 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("小米 加工批次 changed state version=%d",r.Version) }
}
