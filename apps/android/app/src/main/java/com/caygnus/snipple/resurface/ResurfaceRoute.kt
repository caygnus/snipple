package com.caygnus.snipple.resurface

import kotlinx.serialization.Serializable

@Serializable
data object RemindersRoute

@Serializable
data class DigestRoute(val id: String? = null)
