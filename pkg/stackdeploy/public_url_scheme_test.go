package stackdeploy

import (
	"context"

	"github.com/axernel-labs/stackdome/pkg/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Public URL output scheme", func() {
	httpsScheme := func(models.Port) string { return models.OutputURLSchemeHTTPS }

	publicPort := func(name string, number int, fqdn string) models.Port {
		return models.Port{Name: name, Number: number, Protocol: models.PortProtocolHTTP, ExposedToPublic: true, ExposedFqdn: fqdn}
	}

	It("resolves a self-output public_url with the public endpoint scheme", func() {
		stack := &models.Stack{
			ID: "stack-1",
			StackResources: []*models.StackResource{
				{
					ID:        "res-api",
					Name:      "api",
					Namespace: "app",
					ExecutionConfig: &models.ExecutionConfig{
						Env: []models.EnvVar{{Name: "PUBLIC_URL", SelfOutput: models.OutputNamePublicURL}},
					},
					Ports: models.Ports{publicPort("http", 8080, "api.example.com")},
				},
			},
		}

		effective, err := NewResolver(ResolverSpec{PublicURLScheme: httpsScheme}).Resolve(context.Background(), stack)

		Expect(err).NotTo(HaveOccurred())
		Expect(envValue(effective, "api", "PUBLIC_URL")).To(Equal("https://api.example.com"))
	})

	It("resolves multi-port self-output public_url.<port> keys with the public endpoint scheme", func() {
		stack := &models.Stack{
			ID: "stack-1",
			StackResources: []*models.StackResource{
				{
					ID:   "res-api",
					Name: "api",
					ExecutionConfig: &models.ExecutionConfig{
						Env: []models.EnvVar{
							{Name: "API_URL", SelfOutput: models.OutputNamePublicURL + ".api"},
							{Name: "METRICS_URL", SelfOutput: models.OutputNamePublicURL + ".metrics"},
						},
					},
					Ports: models.Ports{
						publicPort("api", 8080, "api.example.com"),
						publicPort("metrics", 9090, "metrics.example.com"),
					},
				},
			},
		}

		effective, err := NewResolver(ResolverSpec{PublicURLScheme: httpsScheme}).Resolve(context.Background(), stack)

		Expect(err).NotTo(HaveOccurred())
		Expect(envValue(effective, "api", "API_URL")).To(Equal("https://api.example.com"))
		Expect(envValue(effective, "api", "METRICS_URL")).To(Equal("https://metrics.example.com"))
	})

	It("resolves direct and templated resource-output connections with the public endpoint scheme", func() {
		stack := &models.Stack{
			ID: "stack-1",
			StackResources: []*models.StackResource{
				{
					ID:        "res-api",
					Name:      "api",
					Namespace: "default",
					Ports:     models.Ports{publicPort("http", 8080, "api.example.com")},
				},
				{
					ID:              "res-web",
					Name:            "web",
					ExecutionConfig: &models.ExecutionConfig{},
				},
			},
			Connections: models.StackConnections{
				{
					ID:   "api-web",
					Kind: models.ConnectionKindEnv,
					From: models.TopologyNodeRef{Type: models.TopologyNodeTypeStackResource, Name: "api"},
					To:   models.TopologyNodeRef{Type: models.TopologyNodeTypeStackResource, Name: "web"},
					Mappings: []models.ConnectionMapping{
						{
							Target: models.ConnectionTarget{Type: models.ConnectionTargetTypeEnv, Name: "API_PUBLIC_URL"},
							Value:  models.ValueRef{Output: models.OutputNamePublicURL},
						},
						{
							Target: models.ConnectionTarget{Type: models.ConnectionTargetTypeEnv, Name: "API_INTERNAL_URL"},
							Value:  models.ValueRef{Output: models.OutputNameURL},
						},
						{
							Target: models.ConnectionTarget{Type: models.ConnectionTargetTypeEnv, Name: "CALLBACK"},
							Value: models.ValueRef{
								Template: "{{ public_url }}/callback",
								Values:   map[string]models.OutputValueRef{"public_url": {Output: models.OutputNamePublicURL}},
							},
						},
					},
				},
			},
		}

		effective, err := NewResolver(ResolverSpec{PublicURLScheme: httpsScheme}).Resolve(context.Background(), stack)

		Expect(err).NotTo(HaveOccurred())
		Expect(envValue(effective, "web", "API_PUBLIC_URL")).To(Equal("https://api.example.com"))
		Expect(envValue(effective, "web", "API_INTERNAL_URL")).To(Equal("http://api.default.svc:8080"))
		Expect(envValue(effective, "web", "CALLBACK")).To(Equal("https://api.example.com/callback"))
	})

	It("keeps http public URLs for HTTP-only endpoints", func() {
		stack := &models.Stack{
			ID: "stack-1",
			StackResources: []*models.StackResource{
				{
					ID:              "res-api",
					Name:            "api",
					ExecutionConfig: &models.ExecutionConfig{Env: []models.EnvVar{{Name: "PUBLIC_URL", SelfOutput: models.OutputNamePublicURL}}},
					Ports:           models.Ports{publicPort("http", 8080, "api.127-0-0-1.nip.io")},
				},
			},
		}

		effective, err := NewResolver(ResolverSpec{PublicURLScheme: func(models.Port) string {
			return models.OutputURLSchemeHTTP
		}}).Resolve(context.Background(), stack)

		Expect(err).NotTo(HaveOccurred())
		Expect(envValue(effective, "api", "PUBLIC_URL")).To(Equal("http://api.127-0-0-1.nip.io"))
	})

	It("defaults public URLs to http when no scheme is supplied", func() {
		stack := &models.Stack{
			ID: "stack-1",
			StackResources: []*models.StackResource{
				{
					ID:              "res-api",
					Name:            "api",
					ExecutionConfig: &models.ExecutionConfig{Env: []models.EnvVar{{Name: "PUBLIC_URL", SelfOutput: models.OutputNamePublicURL}}},
					Ports:           models.Ports{publicPort("http", 8080, "api.example.com")},
				},
			},
		}

		effective, err := NewResolver(ResolverSpec{}).Resolve(context.Background(), stack)

		Expect(err).NotTo(HaveOccurred())
		Expect(envValue(effective, "api", "PUBLIC_URL")).To(Equal("http://api.example.com"))
	})
})
