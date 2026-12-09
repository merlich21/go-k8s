from locust import HttpUser, task, between
import random

class IngestUser(HttpUser):
    wait_time = between(0.0, 0.0)

    @task(10)
    def normal(self):
        rps = random.randint(900, 1100)
        self.client.post("/ingest", json={"timestamp": 0, "cpu": 0.55, "rps": rps})

    @task(1)
    def burst(self):
        self.client.post("/ingest", json={"timestamp": 0, "cpu": 0.8, "rps": 2200})
