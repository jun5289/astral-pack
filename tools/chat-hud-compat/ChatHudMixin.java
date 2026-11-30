package dev.astral.chathud;

import com.mojang.blaze3d.systems.RenderSystem;
import net.minecraft.class_310;
import net.minecraft.class_329;
import net.minecraft.class_332;
import net.minecraft.class_338;
import net.minecraft.class_9779;
import org.joml.Matrix4f;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Unique;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.Redirect;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

@Mixin(value = class_329.class, remap = false)
abstract class ChatHudMixin {
    @Unique private class_338 astral$queuedChat;
    @Unique private final Matrix4f astral$chatTransform = new Matrix4f();
    @Unique private int astral$chatTick;
    @Unique private int astral$chatMouseX;
    @Unique private int astral$chatMouseY;

    @Inject(method = "method_1753", at = @At("HEAD"))
    private void astral$beginHud(class_332 graphics, class_9779 tick, CallbackInfo callback) {
        astral$queuedChat = null;
    }

    @Redirect(method = "method_55802", at = @At(value = "INVOKE",
            target = "Lnet/minecraft/class_338;method_1805(Lnet/minecraft/class_332;IIIZ)V"))
    private void astral$deferUnfocusedChat(class_338 chat, class_332 graphics, int tick,
                                         int mouseX, int mouseY, boolean focused) {
        if (focused || class_310.method_1551().field_1755 != null) {
            chat.method_1805(graphics, tick, mouseX, mouseY, focused);
            return;
        }

        astral$queuedChat = chat;
        astral$chatTick = tick;
        astral$chatMouseX = mouseX;
        astral$chatMouseY = mouseY;
        astral$chatTransform.set(graphics.method_51448().method_23760().method_23761());
    }

    @Inject(method = "method_1753", at = @At("RETURN"))
    private void astral$drawChatAboveHud(class_332 graphics, class_9779 tick, CallbackInfo callback) {
        var chat = astral$queuedChat;
        if (chat == null) {
            return;
        }

        astral$queuedChat = null;
        graphics.method_51452();
        RenderSystem.disableDepthTest();
        var pose = graphics.method_51448();
        pose.method_22903();
        try {
            pose.method_23760().method_23761().set(astral$chatTransform);
            chat.method_1805(graphics, astral$chatTick, astral$chatMouseX, astral$chatMouseY, false);
            graphics.method_51452();
        } finally {
            pose.method_22909();
            RenderSystem.disableDepthTest();
        }
    }
}
