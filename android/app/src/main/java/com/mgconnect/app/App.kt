package com.mgconnect.app

import android.app.Application
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.Notices

class App : Application() {
    override fun onCreate() {
        super.onCreate()
        Notices.channels(this)
        Core.start(this)
    }
}
