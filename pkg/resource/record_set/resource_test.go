package record_set

import (
	"errors"
	"testing"

	svcapitypes "github.com/aws-controllers-k8s/route53-controller/apis/v1alpha1"
	ackerrors "github.com/aws-controllers-k8s/runtime/pkg/errors"
)

func Test_PopulateResourceFromAnnotation(t *testing.T) {
	tests := []struct {
		testName string
		fields   map[string]string
		wantErr  bool
	}{
		{
			testName: "adopts without id",
			fields: map[string]string{
				"hostedZoneID": "Z1234",
				"name":         "www",
				"recordType":   "A",
			},
		},
		{
			testName: "missing hostedZoneID is terminal",
			fields: map[string]string{
				"name":       "www",
				"recordType": "A",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			r := &resource{ko: &svcapitypes.RecordSet{}}
			err := r.PopulateResourceFromAnnotation(tt.fields)
			if tt.wantErr {
				var terminal *ackerrors.TerminalError
				if !errors.As(err, &terminal) {
					t.Fatalf("expected terminal error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if r.ko.Status.ID != nil {
				t.Errorf("expected Status.ID nil, got %q", *r.ko.Status.ID)
			}
			if got := *r.ko.Spec.HostedZoneID; got != tt.fields["hostedZoneID"] {
				t.Errorf("HostedZoneID = %q, want %q", got, tt.fields["hostedZoneID"])
			}
			if got := *r.ko.Spec.Name; got != tt.fields["name"] {
				t.Errorf("Name = %q, want %q", got, tt.fields["name"])
			}
			if got := *r.ko.Spec.RecordType; got != tt.fields["recordType"] {
				t.Errorf("RecordType = %q, want %q", got, tt.fields["recordType"])
			}
		})
	}
}
