package com.caygnus.snipple

import okhttp3.OkHttpClient

fun OkHttpClient.Builder.logRequests(): OkHttpClient.Builder = this
