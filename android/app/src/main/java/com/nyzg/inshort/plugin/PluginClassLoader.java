package com.nyzg.inshort.plugin;

import android.util.Pair;

import com.nyzg.inshort.MainApp;

import org.jf.dexlib2.DexFileFactory;
import org.jf.dexlib2.Opcodes;
import org.jf.dexlib2.dexbacked.reference.DexBackedMethodReference;

import java.io.File;
import java.io.IOException;
import java.io.PrintStream;
import java.util.HashSet;
import java.util.Set;

import dalvik.system.DexClassLoader;

final public class PluginClassLoader extends DexClassLoader {
    private static final class ForbiddenDetector {
        private static volatile ForbiddenDetector self;

        public static ForbiddenDetector getInst() {
            if (self != null) {
                return self;
            }
            synchronized (ForbiddenDetector.class) {
                if (self != null) {
                    return self;
                }
                self = new ForbiddenDetector();
            }
            return self;
        }

        private ForbiddenDetector() {
        }

        private final Set<Pair<String, String>> forbiddenMp = new HashSet<>();

        public boolean isLegal(DexBackedMethodReference methodSection) {
            return !forbiddenMp.contains(new Pair<>(methodSection.getDefiningClass(), methodSection.getName()));
        }

        synchronized public void appendForbiddenMethod(Class<?> clazz, String method) {
            forbiddenMp.add(new Pair<>("L" + clazz.getName().replace('.', '/') + ";", method));
        }
    }

    static {
        ForbiddenDetector.getInst().appendForbiddenMethod(PrintStream.class, "println");
    }

    public PluginClassLoader(String dexPath) {
        super(dexPath, new File(MainApp.Companion.getMAppCtx().getFilesDir(), "plugin").getAbsolutePath(), null, getSystemClassLoader());
        try {
            var dexFile = DexFileFactory.loadDexFile(new File(dexPath), Opcodes.getDefault());
            var detector = ForbiddenDetector.getInst();
            for (var i : dexFile.getMethodSection()) {
                if (!detector.isLegal(i)) {
                    throw new SecurityException(String.format("插件调用了被禁止的方法: %s %s", i.getDefiningClass(), i.getName()));
                }
            }
        } catch (IOException e) {
            throw new RuntimeException("无法检查插件");
        } catch (SecurityException e) {
            throw new RuntimeException(e);
        }
    }

    @Override
    protected Class<?> loadClass(String name, boolean resolve) throws ClassNotFoundException {
        /*
        这里姑且放行，后续类加载器需要强制禁止加载File、Socket等重要文件，只允许调用系统的API
         */
        return super.loadClass(name, resolve);
    }
}
