const appJson = require('./app.json').expo

const version = process.env.APP_VERSION || appJson.version
const parsedVersionCode = Number(process.env.APP_VERSION_CODE || 1)
const versionCode =
  Number.isInteger(parsedVersionCode) && parsedVersionCode > 0 ? parsedVersionCode : 1

const signingConfigured = Boolean(
  process.env.ANDROID_KEYSTORE_PASSWORD &&
    process.env.ANDROID_KEY_ALIAS &&
    process.env.ANDROID_KEY_PASSWORD
)

module.exports = () => ({
  ...appJson,
  version,
  android: {
    ...appJson.android,
    versionCode,
  },
  plugins: [
    ...(appJson.plugins || []),
    ...(signingConfigured ? [require('./plugins/withAndroidReleaseSigning')] : []),
  ],
})
