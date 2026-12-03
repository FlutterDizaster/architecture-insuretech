from locust import HttpUser, between, task


class WebsiteUser(HttpUser):
    wait_time = between(1, 5)

    @task
    def index(self):
        # без keep-alive, чтобы запросы расходились по всем подам, а не оставались на первом
        self.client.get("/", headers={"Connection": "close"})
