const { withAppBuildGradle } = require('expo/config-plugins')

const releaseSigning = `
        release {
            storeFile file('release.keystore')
            storePassword System.getenv("ANDROID_KEYSTORE_PASSWORD")
            keyAlias System.getenv("ANDROID_KEY_ALIAS")
            keyPassword System.getenv("ANDROID_KEY_PASSWORD")
        }
`

function configureReleaseSigning(contents) {
  if (!/signingConfigs\s*\{/.test(contents)) {
    return contents
  }
  if (contents.includes('signingConfig signingConfigs.release')) {
    return contents
  }

  let updated = contents.replace(/(signingConfigs\s*\{)/, `$1${releaseSigning}`)
  const debugSigning = 'signingConfig signingConfigs.debug'
  const index = updated.lastIndexOf(debugSigning)
  if (index === -1) {
    return updated
  }

  return (
    updated.slice(0, index) +
    'signingConfig signingConfigs.release' +
    updated.slice(index + debugSigning.length)
  )
}

module.exports = function withAndroidReleaseSigning(config) {
  return withAppBuildGradle(config, (mod) => {
    if (mod.modResults.language === 'groovy') {
      mod.modResults.contents = configureReleaseSigning(mod.modResults.contents)
    }
    return mod
  })
}
