package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0024(t *testing.T) {
 r:=request.Request{ID:"0024",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 村级申报 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("杂粮面 村级申报 changed state version=%d",r.Version) }
}
