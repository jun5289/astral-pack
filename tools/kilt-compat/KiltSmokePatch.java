import java.io.*;
import java.nio.file.*;
import java.util.jar.*;
import org.objectweb.asm.*;

class KiltSmokePatch {
    private static final String NETWORK = "xyz/bluspring/kilt/mixin/compat/fabric_api/network/ServerConfigurationNetworkAddonMixin.class";
    private static final String DUNGEON = "xyz/bluspring/kilt/injects/world/level/levelgen/feature/MonsterRoomFeatureInject.class";

    private static byte[] patch(String path, byte[] bytes) {
        var reader = new ClassReader(bytes);
        var writer = new ClassWriter(reader, ClassWriter.COMPUTE_FRAMES);
        var edits = new int[1];
        reader.accept(new ClassVisitor(Opcodes.ASM9, writer) {
            @Override
            public MethodVisitor visitMethod(int access, String name, String desc, String signature, String[] exceptions) {
                var delegate = super.visitMethod(access, name, desc, signature, exceptions);
                if (path.equals(DUNGEON) && name.equals("kilt$tryReturnRandomDungeonMob")) {
                    return new MethodVisitor(Opcodes.ASM9, delegate) {
                        @Override
                        public void visitMethodInsn(int opcode, String owner, String method, String descriptor, boolean itf) {
                            if (!method.equals("getRandomMonsterRoomMob") || !owner.endsWith("/MonsterRoomHooks")) {
                                super.visitMethodInsn(opcode, owner, method, descriptor, itf);
                                return;
                            }
                            var start = new Label();
                            var end = new Label();
                            var fallback = new Label();
                            var done = new Label();
                            visitTryCatchBlock(start, end, fallback, "java/util/NoSuchElementException");
                            visitLabel(start);
                            super.visitMethodInsn(opcode, owner, method, descriptor, itf);
                            visitLabel(end);
                            visitJumpInsn(Opcodes.GOTO, done);
                            visitLabel(fallback);
                            visitInsn(Opcodes.POP);
                            visitVarInsn(Opcodes.ALOAD, 1);
                            visitLabel(done);
                            edits[0]++;
                        }
                    };
                }
                if (!path.equals(NETWORK) || !name.equals("kilt$setupNeoConnection")) return delegate;
                return new MethodVisitor(Opcodes.ASM9, delegate) {
                    boolean registration;
                    @Override
                    public void visitMethodInsn(int opcode, String owner, String method, String descriptor, boolean itf) {
                        if (method.equals("createRegistrationPayload")) registration = true;
                        if (registration && method.equals("sendPacket")) {
                            var skip = new Label();
                            visitVarInsn(Opcodes.ASTORE, 2);
                            visitInsn(Opcodes.POP);
                            visitVarInsn(Opcodes.ALOAD, 2);
                            visitJumpInsn(Opcodes.IFNULL, skip);
                            visitVarInsn(Opcodes.ALOAD, 0);
                            visitVarInsn(Opcodes.ALOAD, 2);
                            super.visitMethodInsn(opcode, owner, method, descriptor, itf);
                            visitLabel(skip);
                            registration = false;
                            edits[0]++;
                        } else {
                            super.visitMethodInsn(opcode, owner, method, descriptor, itf);
                        }
                    }
                };
            }
        }, 0);
        int expected = path.equals(NETWORK) ? 2 : 1;
        if (edits[0] != expected) throw new IllegalStateException(path + ": edits " + edits[0]);
        return writer.toByteArray();
    }

    public static void main(String[] args) throws IOException {
        int replacements = 0;
        try (var input = new JarFile(args[0]); var output = new JarOutputStream(Files.newOutputStream(Path.of(args[1])))) {
            for (var entries = input.entries(); entries.hasMoreElements();) {
                var entry = entries.nextElement();
                var name = entry.getName();
                byte[] bytes;
                try (var stream = input.getInputStream(entry)) { bytes = stream.readAllBytes(); }
                if (name.equals(NETWORK) || name.equals(DUNGEON)) {
                    bytes = patch(name, bytes);
                    replacements++;
                }
                var replacement = new JarEntry(name);
                replacement.setTime(entry.getTime());
                output.putNextEntry(replacement);
                output.write(bytes);
                output.closeEntry();
            }
        }
        if (replacements != 2) throw new IllegalStateException("Expected two patched classes");
    }
}
