---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:mrdp-problem
1. $a = 2x$と$a = 3x + 1$。
2. $x$ の場合は $(a - b)^2 = x + 1$ のとき、正確に $a \ne b$。
3. $x_1 + 2$ の代わりに $x_1$ を使用すると、値 $x_1 = 1$ は、素数を含む $2$ 以降のすべての数値 $a = x_2 + 2$ を与えます。
:::

::: answer chk:mrdp-goal
1. いいえ、$K$ は c.e. なので、@thm:mrdp-mrdp によるディオファンティンですが、$\overline{K}$ は c.e. ではありません。 (@prop:cenum-k-ce) つまり、@thm:mrdp-ce のディオファンティーヌではありません。
2. これがないと、$1 - p^2$ の正の値は $1$ のみになります。係数 $a$ により、値は $a$ と等しくなります ($p(a, x) = 0$)。
3. $\mathbb{Z}$ を超える方法では、@sec:mrdp-problem の 4 つの平方置換によって $\mathbb{N}$ を超える 1 が得られますが、$\mathbb{N}$ を超える方法はありません。
:::

::: answer chk:mrdp-pell
1. $x_3(3) = 99$、$y_3(3) = 35$、および $99^2 - 8 \cdot 35^2 = 9801 - 9800 = 1$。
2. $a - 1 = 4$、$y_{10}(5) \equiv 10 \equiv 2 \pmod 4$のパート1による。
3. $i = 0$ の場合は失敗します。$a = 2$ と $n = 1$、$x_0 \equiv x_2 \pmod{x_1}$、および $2$ では、$0$ でも $4$ でもありません。
:::

::: answer chk:mrdp-exponential
1. 式 (7)、(5) の $b \equiv 1 \pmod{4y}$ からの $t \equiv j \pmod{4y}$。式 (6)、(5) の $b \equiv a \pmod u$ からの $s \equiv x_j \pmod u$。
2. はい: $5 = 101_2$ および $13 = 1101_2$。確かに$\binom{13}{5} = 1287$は奇妙です。
3. 数字 $\binom{n}{i}$ は、基数より小さいか、桁上げが混在する必要があり、最大 $2^n$ まで可能です。
:::

::: answer chk:mrdp-bounded
1. すべての素数 $p \le Q$ は $Q! = t$ を除算しますが、$t$ と $1 + kt$ の両方を除算する素数はありません。
2. $288 = 15 \cdot 19 + 3$。
3. $u$ を超え、すべての証人で $|P|$ を制限する 1 つの $Q$ が必要です。これにより、各 $p > Q$ を法とした剰余が証人 $x_i \le u$ になります。 $u$ がなければ、そのような $Q$ は存在しません。次に、@cor:mrdp-bounded は、$u$ を未知にすることで境界を削除します。
:::

::: answer chk:mrdp-theorem
1. $\forall z < t \, \psi$ から @cor:mrdp-bounded までのケース。
2. $L_1$ には $1, 0, 0, 1, 0, 0, 1, 0$ という数字があり、$M_1$ には $1, 0, 0, 1, 0, 0, 0, 0$ という数字が入ります。
3. 命令が変更されないレジスタは実行全体にわたって $0$ を保持するため、$\mathrm{dec}(z, n + 1)$ は常に $n + 1$ にジャンプします。
:::

## 演習

::: solution exr:mrdp-odd-composites
$a = (2x + 3)(2y + 3)$: 両方の因数が奇数であり、少なくとも $3$ であり、すべての奇数の合成にはそのような因数分解が行われます。
:::

::: solution exr:mrdp-order
$x \le y$は$\exists w \, (x + w = y)$です。すると、$z = \max(x, y)$は$(z = x \wedge y \le x) \vee (z = y \wedge x \le y)$となり、$\min$は$\le$を反転したものと同じになります。 @prop:mrdp-closureを使用してください。
:::

::: solution exr:mrdp-descent
ステップは$(x, y) \mapsto (2x - 3y, 2y - x)$です。 $(26, 15)$、$(7, 4)$、$(2, 1)$、$(1, 0)$の4つのステップが与えられるため、$(97, 56) = (x_4(2), y_4(2))$となります。
:::

::: solution exr:mrdp-coprime
$a, b \ge 1$、$\gcd(a, b) = 1$ の場合は、一部の $x, y \in \mathbb{N}$ の場合は $a x = b y + 1$ になります。 $\gcd(a, b) = 1$の場合は、$x \ge 1$を$a x \equiv 1 \pmod b$と組み合わせてください。逆に、公約数は $1$ を割ります。 $\gcd(a, 0) = a$ なので、セットは $\{ (a, b) : \exists x \, \exists y \, a x = b y + 1 \} \cup \{ (0, 1) \}$ となり、方程式は $(1, 0)$ をカバーします。
:::

::: solution exr:mrdp-not-divides
$x = 0$ と $y \ge 1$ の場合は $x \nmid y$、または $y = q x + r$ と $1 \le r < x$。どちらの部分も $r = s + 1$ と $r + w + 1 = x$ を持つディオファンティンであり、それらの結合も同様です。
:::

::: solution exr:mrdp-double
$m = n$、$x_{2n} = x_n^2 + d y_n^2 = 2 x_n^2 - 1$、$d y_n^2 = x_n^2 - 1$ による、および $y_{2n} = 2 x_n y_n$。つまり、$x_6(2) = 2 \cdot 676 - 1 = 1351$と$y_6(2) = 2 \cdot 26 \cdot 15 = 780$です。
:::

::: solution exr:mrdp-mod-a
$x_{n + 1} = 2a x_n - x_{n - 1}$による$n$の誘導。モジュロ $a - 1$、$2a \equiv 2$、$x_0 = 1$、$x_1 = a \equiv 1$、$2 - 1 = 1$。モジュロ $a + 1$、$2a \equiv -2$、$x_1 = a \equiv -1$、および $-2 (-1)^n - (-1)^{n - 1} = (-1)^{n + 1}$。
:::

::: solution exr:mrdp-power-two
$a = 0$ または $a$ に少なくとも $3$ の奇数係数がある場合、$a$ は $2$ のべき乗ではありません。したがって、セットは $\{ 0 \} \cup \{ (2x + 3)(y + 1) : x, y \in \mathbb{N} \}$ であり、2 つのディオファントス セットの和集合です。 $2$のパワーは$\{ a : \exists k \, a = 2^k \}$、ディオファンティンは@thm:mrdp-exponentialと@prop:mrdp-closureです。
:::

::: solution exr:mrdp-primes-bounded
$p \ge 2$ および $\forall k \le p \, (k \le 1 \vee k = p \vee k \nmid p)$ の場合、$p$ は正確に素数になります。括弧内の関係は、@exr:mrdp-not-divides と @prop:mrdp-closure によるディオファントスであるため、@cor:mrdp-bounded と $y = p$ により、関係全体がディオファントスになります。
:::

::: solution exr:mrdp-register-small
実行は $(1; 0, 3)$、$(2; 0, 2)$、つまり $s = 1$ です。 $B/2 > 2$ と $B/2 > 3 + 1$ が必要なので、$K = 4$ と $B = 16$ になります。次に、$I = 17$、$R_1 = 3 + 2 \cdot 16 = 35$、$Z_1 = 17$、$L_1 = 1$、$L_2 = 16$、$M_1 = 1$、$X_1 = 16$。 $R_1$ の条件 (9) は $35 + 16 = 51 \equiv 3 + 16 \cdot 35 = 563 \pmod{256}$ を読み取り、これが成立します。 `TestRegisterSmall` はこれらの番号をチェックします。
:::

::: solution exr:mrdp-pell-units
$y \ge 1$なら$x^2 = 1 + d y^2 \ge a^2$、つまり$x + y \sqrt{d} \ge \varepsilon$。 $\alpha = x + y \sqrt{d} \ge 1$ とし、$\varepsilon^n \le \alpha < \varepsilon^{n + 1}$ で $n$ を選択します。次に、整数 $r, s$、$r^2 - d s^2 = 1$、および $1 \le \beta < \varepsilon$ を含む $\beta = \alpha (a - \sqrt{d})^n = r + s \sqrt{d}$。その逆の $r - s \sqrt{d}$ は $(0, 1]$ にあるため、$r > 0$ と $s \ge 0$ になります。最初の部分は $(r, s) = (1, 0)$ なので、$\alpha = \varepsilon^n$ になります。
:::

::: solution exr:mrdp-gcd-y
$m = 0$ または $n = 0$ の場合、$y_0 = 0$ のように主張は明確です。 $g = \gcd(m, n)$にしましょう。 @prop:mrdp-congruences のパート 4 により、$y_g$ は $y_m$ と $y_n$ を分割します。逆に、$u m = v n + g$ を $u, v \in \mathbb{N}$ と書きます。次に$y_{um} = x_g y_{vn} + x_{vn} y_g$。 $y_m$ と $y_n$ の公約数 $c$ は、$y_{um}$ と $y_{vn}$ を除算するため、$x_{vn} y_g$ になります。 $\gcd(x_{vn}, y_{vn}) = 1$、$c \mid y_g$として。
:::

::: solution exr:mrdp-infinitely-many
$p(x_1, \dots, x_k)$ が与えられた場合、$z$ が発生しない $x_1, \dots, x_k, z$ の多項式として表示します。 $p$ の $\mathbb{N}^k$ にゼロが 1 つあるのと同じように、$\mathbb{N}^{k + 1}$ には無限に多くのゼロがあります。したがって、新しい質問のアルゴリズムは、@thm:mrdp-tenth に対するヒルベルトの問題を解決します。
:::

::: solution exr:mrdp-positive
$p(x_1, \dots, x_k) = 0$ には、$p(x_1 - 1, \dots, x_k - 1) = 0$ に正の整数の解があるときとまったく同じように、$\mathbb{N}$ に解があります。正の整数のアルゴリズムは、@thm:mrdp-tenth に対して $\mathbb{N}$ に関する問題を解決します。
:::

::: solution exr:mrdp-matiyasevich1970
ID は $n = 0$ で保持され、$n + 1$ の値は $F_{n + 2} F_n - F_{n + 1}^2$ であり、$n$ の値を引いたものに等しくなります。解決策には、$y$ の帰納法を使用します。 $y \le 1$の場合、$(0, 1)$と$(1, 1)$になります。 $y \ge 2$ の場合、$1 \le x < y$、$y > 2x$ は $y(y - x) - x^2 > x^2 \ge 1$ になります。したがって、$(y - x, x)$ は、$(F_n, F_{n + 1})$ と等しい $y - x \le x < y$、および $(x, y) = (F_{n + 1}, F_{n + 2})$ を使用したソリューションです。

$Q = \left(\begin{smallmatrix} 1 & 1 \\ 1 & 0 \end{smallmatrix}\right)$、$Q^n = F_n Q + F_{n - 1} \mathrm{Id}$なので、$Q^{nl} \equiv F_{n - 1}^l \mathrm{Id} + l F_{n - 1}^{l - 1} F_n Q \pmod{F_n^2}$、$F_{nl} \equiv l F_{n - 1}^{l - 1} F_n$。 @prop:mrdp-congruences のパート 4 と同様に、$F_n \mid F_m$ は $n \ge 3$ に対して $m = nl$ を与えます。 $m = qn + r$ を $0 \le r < n$ と書きます。 $q \ge 1$の場合、加算式$F_{i + j} = F_i F_{j + 1} + F_{i - 1} F_j$は$F_m = F_{qn} F_{r + 1} + F_{qn - 1} F_r$となります。ここでは $F_n \mid F_{qn}$、正体によると $\gcd(F_{qn}, F_{qn - 1}) = 1$、つまり $F_n \mid F_r$ になります。これは $q = 0$ にも当てはまり、$F_r < F_n$ は $r = 0$ を強制法します。次に、$F_n^2 \mid F_m$ は $F_n \mid l F_{n - 1}^{l - 1}$ となるため、$F_n \mid l$ になります。
:::

::: solution exr:mrdp-davis1973
$p = rs$ と $1 < r < p$ の場合は、$r \mid (p - 1)!$。 $p$ が素数の場合、$(p - 1)!$ の因数は $p$ で割り切れません。したがって、$p$ は、$p \ge 2$、$m = (p - 1)!$、$\gcd(m, p) = 1$ のとき正確に素数になります。これは、@prop:mrdp-binomial と @exr:mrdp-coprime によるディオファンティンです。双子素数は、$p$ と $p$ および $p + 2$ 素数、結合です。この集合が無限であるかどうかは、$\forall n \, \exists p > n$ のステートメントであり、可解性の問題ではありません。また、@exr:mrdp-infinitely-many によって、そのような問題を決定する一般的な方法はありません。
:::

::: solution exr:mrdp-compute
1. `CheckPell` では障害が見つかりません。 $50$ までのすべてのインデックスについては、方程式、範囲、加算式、および @prop:mrdp-congruences のパート 1、3、4、および $m \le 12$ については、パート 5 と @prop:mrdp-step-down モジュロ $x_m$ をチェックします。
2. `Check` はすべての偶数入力に対して合格し、$s = 3x/2 + 1$: 2 つのデクリメントごとに 3 ステップかかり、行 1 の最後のテストには 1 ステップかかります。
3. $R_1$ の条件 (9) は、実行後に数字が続かないため、失敗します。
:::

::: solution exr:mrdp-lean
```lean
import Mathlib.NumberTheory.PellMatiyasevic

example : (26 : ℤ) ^ 2 - 3 * 15 ^ 2 = 1 := by norm_num

example (n : ℕ) :
    Pell.xn (by norm_num : 1 < 2) n * Pell.xn (by norm_num : 1 < 2) n
      - 3 * Pell.yn (by norm_num : 1 < 2) n * Pell.yn (by norm_num : 1 < 2) n = 1 :=
  Pell.pell_eq (by norm_num : 1 < 2) n
```

Mathlib では、`Pell.pell_eq` は $\mathbb{N}$ の $x_n^2 - (a \cdot a - 1) y_n^2 = 1$ を示し、$a = 2$ の場合、係数 $2 \cdot 2 - 1$ は計算によって $3$ に減ります。これが@def:mrdp-pell-sequenceの正体であり、$(26, 15)$は$n = 3$と対になります。
:::
