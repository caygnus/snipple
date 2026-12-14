package com.caygnus.snipple.push

import com.caygnus.snipple.api.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

@Serializable
private data class RegisterDeviceRequest(@SerialName("fcm_token") val fcmToken: String)

class PushApi(private val api: ApiClient) {
    suspend fun registerDevice(fcmToken: String) = api.post<RegisterDeviceRequest, JsonObject>("/v1/devices", RegisterDeviceRequest(fcmToken))

    suspend fun unregisterDevice(fcmToken: String) = api.delete("/v1/devices", listOf("fcm_token" to fcmToken))
}
