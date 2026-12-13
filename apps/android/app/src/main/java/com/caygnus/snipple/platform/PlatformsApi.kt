package com.caygnus.snipple.platform

import com.caygnus.snipple.api.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PlatformInfo(val slug: String, val name: String, @SerialName("icon_url") val iconUrl: String)

class PlatformsApi(private val api: ApiClient) {
    suspend fun listPlatforms(): List<PlatformInfo> = api.get<List<PlatformInfo>?>("/v1/platforms").orEmpty()
}
