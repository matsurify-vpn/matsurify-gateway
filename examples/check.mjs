const response = await fetch("https://example.com", {
  signal: AbortSignal.timeout(15000),
})
console.log(response.status)
