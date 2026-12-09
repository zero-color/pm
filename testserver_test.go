package pm

import (
	"testing"

	"cloud.google.com/go/pubsub/v2"
	pb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"cloud.google.com/go/pubsub/v2/pstest"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// newTestClient starts an in-memory Pub/Sub server and returns a client connected to it.
// Both are closed when the test finishes.
func newTestClient(t *testing.T) *pubsub.Client {
	t.Helper()

	srv := pstest.NewServer()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := grpc.NewClient(srv.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to create grpc client: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client, err := pubsub.NewClient(t.Context(), "test-project", option.WithGRPCConn(conn))
	if err != nil {
		t.Fatalf("failed to create pubsub client: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// newTopic creates a topic and a subscription attached to it, both with the given id.
func newTopic(t *testing.T, client *pubsub.Client, id string) (*pubsub.Publisher, *pubsub.Subscriber) {
	t.Helper()

	topic, err := client.TopicAdminClient.CreateTopic(t.Context(), &pb.Topic{
		Name: "projects/test-project/topics/" + id,
	})
	if err != nil {
		t.Fatal(err)
	}
	sub, err := client.SubscriptionAdminClient.CreateSubscription(t.Context(), &pb.Subscription{
		Name:  "projects/test-project/subscriptions/" + id,
		Topic: topic.Name,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client.Publisher(topic.Name), client.Subscriber(sub.Name)
}
