# Aggressive obfuscation is intentional: it raises the bar for client tampering.
-repackageclasses ''
-allowaccessmodification

# kotlinx.serialization: keep serializer companions for all API model classes.
-keepattributes *Annotation*, InnerClasses
-keepclassmembers class kotlinx.serialization.json.** { *** Companion; }
-keepclasseswithmembers class kotlinx.serialization.json.** {
    kotlinx.serialization.KSerializer serializer(...);
}
-keep,includedescriptorclasses class com.frontline.commando.api.**$$serializer { *; }
-keepclassmembers class com.frontline.commando.api.** { *** Companion; }
