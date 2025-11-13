import logger from 'koa-logger'

logger({
  transporter: (str, args) => {
    console.debug('disiini', str, args, typeof args)
  }
})

export default logger