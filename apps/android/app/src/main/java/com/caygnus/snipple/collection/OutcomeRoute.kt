package com.caygnus.snipple.collection

import kotlinx.serialization.Serializable

@Serializable
data class OutcomeRoute(val collectionId: String, val kind: OutcomeKind)
