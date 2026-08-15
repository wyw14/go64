package authorizer

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
	"example.com/go64/grant"
	"example.com/go64/policy"
)

func TestProcessCancellationAndDeduplication(t *testing.T) {
	ctx,cancel:=context.WithCancel(context.Background()); cancel(); calls:=0
	err:=Process(ctx,[]grant.AccessGrant{{ID:"a",Priority:1}},func(grant.AccessGrant)error{calls++;return nil})
	if !errors.Is(err,context.Canceled)||calls!=0 { t.Fatalf("cancel result err=%v calls=%d",err,calls) }
	calls=0; err=Process(context.Background(),[]grant.AccessGrant{{ID:"a",Priority:1},{ID:"a",Priority:1}},func(grant.AccessGrant)error{calls++;return nil})
	if err!=nil||calls!=1 { t.Fatalf("dedupe err=%v calls=%d",err,calls) }
}

func TestExportTransitionDefaultAndExpiry(t *testing.T) {
	want:=errors.New("encode"); if err:=Export(context.Background(),func()([]byte,error){return nil,want},&bytes.Buffer{}); !errors.Is(err,want){t.Fatalf("lost encoder error: %v",err)}
	v:=grant.AccessGrant{ID:"a",State:"new"}; if err:=Transition(&v,"done"); err==nil||v.State!="new" { t.Fatalf("invalid transition changed state: %#v err=%v",v,err) }
	off:=false; if ResolveEnabled(&off,true) { t.Fatal("explicit false was replaced") }
	s:= policy.New(); at:=time.Unix(100,0); s.Save(grant.AccessGrant{ID:"a",UpdatedAt:at}); if Expire(s,at)!=0 { t.Fatal("exact cutoff expired") }
}
