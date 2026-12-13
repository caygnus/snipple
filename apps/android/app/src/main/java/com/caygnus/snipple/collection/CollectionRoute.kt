package com.caygnus.snipple.collection

import kotlinx.serialization.Serializable

@Serializable
data object CollectionsRoute

@Serializable
data class CollectionRoute(val id: String)
