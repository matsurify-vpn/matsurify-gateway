import { fetch, ProxyAgent } from "undici"

const proxy = new ProxyAgent(process.env.PROXY_URL || "http://127.0.0.1:8080")
try {
  const response = await fetch("https://example.com", {
    dispatcher: proxy,
    signal: AbortSignal.timeout(15000),
  })
  console.log(response.status)
  await response.body?.cancel()
} finally {
  await proxy.close()
}
