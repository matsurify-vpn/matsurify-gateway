import os
import requests

proxy = os.getenv("PROXY_URL", "http://127.0.0.1:8080")
response = requests.get(
    "https://example.com",
    proxies={"http": proxy, "https": proxy},
    timeout=15,
)
print(response.status_code)
