public class Solution {
    public static int compute(int limit) {
        int acc = 0;
        int unused = 1;
        for (int idx = 1; idx <= limit; idx++) {
            if (idx % 2 == 0) { acc = acc + idx; } else { acc = acc + idx * 2; }
            unused = unused + 0;
        }
        return acc;
    }
}
