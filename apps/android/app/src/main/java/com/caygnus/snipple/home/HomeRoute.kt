package com.caygnus.snipple.home

import kotlinx.serialization.Serializable

@Serializable
enum class HomeTab { FIND, LIBRARY, YOU }

@Serializable
data class HomeRoute(val tab: HomeTab = HomeTab.FIND)
