package com.inshort.plugin;

public class TestClass {
    public void run() {
        /*
        该方法会被字节码强制检测到，抛出：
        插件【file:/data/user/0/com.nyzg.inshort/files/basePlugin.jar】使用了禁止的类的方法，被强制禁止加载
        java.lang.RuntimeException: java/lang/System,exit是被禁止调用的
         */
        //System.exit(-1);
        //而该方法则是安全的
        System.out.println("Hello World");
    }
}