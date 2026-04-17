package com.nyzg.inshort

import android.app.Application
import android.content.Context
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import java.io.File

class MainApp : Application() {
    companion object {
        private lateinit var instance: MainApp
        lateinit var mScope: CoroutineScope
            private set
        val mAppCtx: Context
            get() = instance.applicationContext
    }


    override fun onCreate() {
        super.onCreate()
        instance = this
        mScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    }

    override fun onTerminate() {
        super.onTerminate()
        mScope.cancel()
    }
}