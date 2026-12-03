public class Sum {
    public static int sum(int n) {
        int s = 0;
        int i = 1;
        while (i <= n) {
            s += (i % 2 == 0) ? i : i * 2;
            i++;
        }
        return s;
    }
}
