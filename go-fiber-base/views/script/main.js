// html script
function PostOauthCallback() {
  const urlParams = new URLSearchParams(window.location.search)
  const hostName = window.location.host
  const paramsBody = Object.fromEntries(urlParams.entries())

  const rinfo = new Request('/api/auth/google/callback', {
    method: 'POST',
    body: JSON.stringify(paramsBody),
    headers: {
      'Content-Type': 'application/json',
    }
  })

  console.log(rinfo)

  fetch(rinfo)
    .catch(err => {
      return console.error('error on callback', err)
    })
    .then(res => {
      console.info('response', res.body)
    })
}

document.onload(() => {
  PostOauthCallback()
})
