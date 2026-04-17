package com.nyzg.inshort.utils

import com.nyzg.inshort.MainApp
import java.io.File
import java.io.FileOutputStream

class AssertUtils {
    companion object {
        /**
         * @return 成功返回路径，失败返回null
         */
        fun copyAssertFileIntoLocalStorage(filename: String): String? {
            try {
                val outputFile = File(MainApp.mAppCtx.filesDir, filename)
                MainApp.mAppCtx.assets.open(filename).use { it0 ->
                    val fileOutStream = FileOutputStream(outputFile)
                    fileOutStream.use {
                        val buffer = ByteArray(size = 8196)
                        var readCount: Int = it0.read(buffer)
                        do {
                            fileOutStream.write(buffer, 0, readCount)
                            readCount = it0.read(buffer)
                        } while (readCount != -1)
                    }
                }
                outputFile.setReadOnly()
                return outputFile.absolutePath
            } catch (_: Exception) {//大多数就是文件不存在
                return null
            }
        }
    }
}