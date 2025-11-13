import dotenv, { type DotenvPopulateInput } from 'dotenv'

type PopupaltedEnv = 'APP_URL' | 'PORT' | 'SECRET' | 'DATABASE_URL'
type ENV = {[k in PopupaltedEnv]: string}

interface extendedENV extends ENV {
  NODE_ENV: 'development' | 'production'
}

// set env path
const env: Partial<extendedENV> = {}

dotenv.config({
  path: '.env',
  quiet: true,
  processEnv: env as unknown as DotenvPopulateInput
})


const isDev = env.NODE_ENV === 'development'

// db path
const dbEntitiesPath = 'src/entities/**/*.entity.{ts,js}'

const config = {
  port: +(env.PORT || 3000),
  debugLog: isDev,
  secret: env.SECRET || 'a108fc93c87e8e69a55e6d5c6d5f14e3',

  dbUrl: env.DATABASE_URL || 'postgresql://postgres:postgres@localhost:5432/postgres',
  dbEntitiesPath: [dbEntitiesPath],
  dbSslConn: !isDev,
}

export { config }

