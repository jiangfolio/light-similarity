public class Main {
    public static int sum(int n) {
        int s = 0;
        for (int i = 1; i <= n; i++) {
            if (i % 2 == 0) {
                s = s + i;
            } else {
                s = s + i * 2;
            }
        }
        return s;
    }
}
