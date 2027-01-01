package vpcpeering

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	. "github.com/onsi/gomega"

	svcapitypes "github.com/crossplane/provider-aws/apis/vpcpeering/v1alpha1"
)

func TestPeerRegion(t *testing.T) {
	p := svcapitypes.VPCPeeringConnectionParameters{Region: "ownerRegion", PeerRegion: aws.String("peerRegion")}
	g := NewWithT(t)
	g.Expect(peerRegion(p)).To(Equal("peerRegion"))
	p.PeerRegion = nil
	g.Expect(peerRegion(p)).To(Equal(p.Region))
}

func TestMissingPeeringRouteInputs(t *testing.T) {
	for _, field := range []string{"vpcID", "peerCidr", "peerVPCID"} {
		t.Run(field, func(t *testing.T) {
			g := NewWithT(t)
			cr := &svcapitypes.VPCPeeringConnection{}
			cr.Spec.ForProvider = svcapitypes.VPCPeeringConnectionParameters{
				VPCID: aws.String("owner"), PeerVPCID: aws.String("peer"), PeerCIDR: aws.String("10.0.0.0/8"),
			}
			cr.Status.AtProvider.VPCPeeringConnectionID = aws.String("pcx-example")
			switch field {
			case "vpcID":
				cr.Spec.ForProvider.VPCID = nil
			case "peerCidr":
				cr.Spec.ForProvider.PeerCIDR = nil
			case "peerVPCID":
				cr.Spec.ForProvider.PeerVPCID = nil
			}

			e := &external{isInternal: true}
			_, err := e.Update(context.Background(), cr)
			g.Expect(err).To(MatchError(ContainSubstring(field)))
			g.Expect(e.Delete(context.Background(), cr)).To(MatchError(ContainSubstring(field)))
		})
	}
}
