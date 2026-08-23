package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestRequestRejectsInvalidTransitionWithoutMutation(t *testing.T) {
 r:=request.Request{ID:"r",Status:request.Submitted,Version:4}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid transition accepted") }
 if r.Status!=request.Submitted || r.Version!=4 { t.Fatalf("request mutated: status=%s version=%d",r.Status,r.Version) }
 if err:=r.Transition(request.Approved); err!=nil { t.Fatal(err) }
}
