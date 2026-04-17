package com.nyzg.inshort;

import android.util.Log;

import com.nyzg.inshort.plugin.PluginClassLoader;
import com.nyzg.inshort.utils.AssertUtils;

import org.junit.Test;

public class TestPluginClassLoader {
    @Test
    public void testClassLoader() {
        String jarPath = AssertUtils.Companion.copyAssertFileIntoLocalStorage("classes.dex");
        if (jarPath == null) {
            Log.e("myTag", "test失败，找不到文件");
            return;
        }
        try {
            PluginClassLoader classLoader = new PluginClassLoader(jarPath);
            Class<?> pluginTestClass = classLoader.loadClass("com.inshort.plugin.TestClass");
            Object plugin = pluginTestClass.getDeclaredConstructor().newInstance();
            var m=pluginTestClass.getMethod("run");
            m.setAccessible(true);
            m.invoke(plugin);
        } catch (Exception e) {
            Log.e("myTag", "", e);
        }
    }
}
