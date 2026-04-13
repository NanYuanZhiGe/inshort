## package tauri app on Windows
npm run tauri build

## package tauri app on Android
1. set up environment variables:
```
ANDROID_HOME=D:\AndroidSdk\
JAVA_HOME=D:\AndroidStudio\jbr
NDK_HOME=D:\android-ndk-r27d-windows\android-ndk-r27d
```
2. run android init:
```
npm run tauri android init
```
3. sign
```
keytool -genkey -v -keystore ./upload-keystore.jks -storetype JKS -keyalg RSA -keysize 2048 -validity 10000 -alias upload
keytool -importkeystore -srckeystore ./upload-keystore.jks -destkeystore ./upload-keystore.jks -deststoretype pkcs12
```
create `keystore.properties` at G:\IMPORTANT\inshort\tauri\inshort\src-tauri\gen\android
```
password=inshort
keyAlias=upload
storeFile=D:/AndroidStudio/key_sign/upload-keystore.jks
```

vim .gitignore add `**/keystore.properties`

in `"G:\IMPORTANT\inshort\tauri\inshort\src-tauri\gen\android\app\build.gradle.kts"`
add
```
import java.io.FileInputStream

 signingConfigs {
    create("release") {
        val keystorePropertiesFile = rootProject.file("keystore.properties")
        val keystoreProperties = Properties()
        if (keystorePropertiesFile.exists()) {
            keystoreProperties.load(FileInputStream(keystorePropertiesFile))
        }

        keyAlias = keystoreProperties["keyAlias"] as String
        keyPassword = keystoreProperties["password"] as String
        storeFile = file(keystoreProperties["storeFile"] as String)
        storePassword = keystoreProperties["password"] as String
    }
}
//.....
        getByName("release") {
        signingConfig = signingConfigs.getByName("release")

```
4. run package command:

npm run tauri android build -- --apk
