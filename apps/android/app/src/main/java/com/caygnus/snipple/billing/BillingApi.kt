package com.caygnus.snipple.billing

import com.caygnus.snipple.api.ApiClient
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

@Serializable
data class UrlResponse(val url: String)

class BillingApi(private val api: ApiClient) {
    suspend fun checkout(): UrlResponse = api.post("/v1/billing/checkout", JsonObject(emptyMap()))

    suspend fun portal(): UrlResponse = api.post("/v1/billing/portal", JsonObject(emptyMap()))
}
