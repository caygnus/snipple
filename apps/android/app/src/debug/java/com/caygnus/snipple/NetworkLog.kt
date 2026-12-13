package com.caygnus.snipple

import com.caygnus.snipple.log.Logger
import okhttp3.OkHttpClient
import okhttp3.logging.HttpLoggingInterceptor

fun OkHttpClient.Builder.logRequests(): OkHttpClient.Builder =
    addNetworkInterceptor(HttpLoggingInterceptor { line -> Logger.d(Logger.NETWORK_TAG) { line } }.apply { level = HttpLoggingInterceptor.Level.BASIC })
