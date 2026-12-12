package config

import "testing"

func validConfig() Config {
	return Config{
		Compare: CompareConf{
			TaskTTLSeconds: 604800,
			SubmissionRoot: "/mnt/similarity-nfs/submissions",
		},
		EtcdRegistry: EtcdConf{
			Endpoints: []string{"127.0.0.1:2379"},
		},
		Nats: NatsConf{
			Url:           "nats://127.0.0.1:4222",
			SubmitSubject: "similarity.tasks.submit",
			ResultSubject: "similarity.tasks.result",
			Durable:       "workers",
		},
	}
}

func TestValidateEtcd(t *testing.T) {
	c := validConfig()
	c.EtcdRegistry.Endpoints = nil
	if err := c.Validate(); err == nil {
		t.Fatal("empty etcd endpoints should fail")
	}
	c.EtcdRegistry.Endpoints = []string{"127.0.0.1:2379"}
	c.EtcdRegistry.LeaseTTLSeconds = -1
	if err := c.Validate(); err == nil {
		t.Fatal("negative lease ttl should fail")
	}
}

func TestValidateNats(t *testing.T) {
	c := validConfig()
	c.Nats.Url = ""
	if err := c.Validate(); err == nil {
		t.Fatal("empty nats url should fail")
	}
	c.Nats.Url = "nats://127.0.0.1:4222"
	c.Nats.Durable = ""
	if err := c.Validate(); err == nil {
		t.Fatal("missing durable should fail")
	}
	c.Nats.Durable = "workers"
	c.Nats.Concurrency = -1
	if err := c.Validate(); err == nil {
		t.Fatal("negative concurrency should fail")
	}
}

func TestValidateAuthOptional(t *testing.T) {
	c := validConfig()
	if err := c.Validate(); err != nil {
		t.Fatal("no auth should be valid:", err)
	}
	c.EtcdRegistry.Username = "root"
	c.EtcdRegistry.Password = "infra123!"
	c.Nats.Username = "admin"
	c.Nats.Password = "infra123!"
	if err := c.Validate(); err != nil {
		t.Fatal("auth config should be valid:", err)
	}
}

func TestValidateCompareBasics(t *testing.T) {
	c := validConfig()
	c.Compare.TaskTTLSeconds = -1
	if err := c.Validate(); err == nil {
		t.Fatal("negative task ttl should fail")
	}
}
