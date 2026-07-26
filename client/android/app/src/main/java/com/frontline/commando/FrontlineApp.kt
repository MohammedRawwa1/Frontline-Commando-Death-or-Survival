package com.frontline.commando

import android.app.Application
import com.frontline.commando.api.ApiClient

/**
 * Global Application instance — provides the single ApiClient used
 * across all ViewModels. In a larger project this would use Hilt DI;
 * for now a manual singleton is sufficient for a game client.
 */
class FrontlineApp : Application() {

    lateinit var api: ApiClient
        private set

    override fun onCreate() {
        super.onCreate()
        instance = this
        api = ApiClient(this)
    }

    override fun onTerminate() {
        super.onTerminate()
        api.close()
    }

    companion object {
        lateinit var instance: FrontlineApp
            private set
    }
}
