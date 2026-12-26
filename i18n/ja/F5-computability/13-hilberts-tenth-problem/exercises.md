---
title: 演習
---

::: exercise exr:mrdp-odd-composites {level=1}
奇数の合成数の集合がディオファントスであることを示します。それに対する多項式を 1 つ与えてください。
:::

::: exercise exr:mrdp-order {level=1}
$x \le y$ がディオファントス関係であり、$z = \max(x, y)$ と $z = \min(x, y)$ も同様であることを示します。
:::

::: exercise exr:mrdp-descent {level=1}
$(97, 56)$ のペアは $x^2 - 3 y^2 = 1$ を解きます。 $(1, 0)$ に到達するまで、@thm:mrdp-pell-solutions の下降ステップを適用します。 $(97, 56)$ はどのインデックス $n$ を持っていますか?
:::

::: exercise exr:mrdp-coprime {level=2}
$\{ (a, b) : \gcd(a, b) = 1 \}$ がディオファンティンであることを示します。 $a = 0$ または $b = 0$ は個別に扱います。
:::

::: exercise exr:mrdp-not-divides {level=2}
「$x$は$y$を分割しない」という関係がディオファントスであることを示します。 $x = 0$には気をつけてください。
:::

::: exercise exr:mrdp-double {level=2}
加算式を使用して、$x_{2n} = 2 x_n^2 - 1$ と $y_{2n} = 2 x_n y_n$ を表示します。 $x_3(2) = 26$ と $y_3(2) = 15$ から $x_6(2)$ と $y_6(2)$ を計算します。
:::

::: exercise exr:mrdp-mod-a {level=2}
すべての $n$ に対して $x_n(a) \equiv 1 \pmod{a - 1}$ と $x_n(a) \equiv (-1)^n \pmod{a + 1}$ を表示します。
:::

::: exercise exr:mrdp-power-two {level=2}
$2$ のべき乗ではない数値の集合がディオファントスであることを示します。次に、@thm:mrdp-exponential を使用して、$2$ の力もディオファントス集合を形成することを示します。
:::

::: exercise exr:mrdp-primes-bounded {level=2}
ウィルソンの定理や @thm:mrdp-mrdp を使わずに、素数が @cor:mrdp-bounded と @exr:mrdp-not-divides によってディオファントス集合を形成することを示します。
:::

::: exercise exr:mrdp-register-small {level=2}
一行プログラム $\mathrm{dec}(1, 2)$ は通常形式です。入力 $x = 3$ については、$s$、@alg:mrdp-arithmetize の最小の $K$、および数値 $I$、$R_1$、$Z_1$、$L_1$、$L_2$、$M_1$ を書き留めます。 @prop:mrdp-registerの条件(9)を確認してください。
:::

::: exercise exr:mrdp-pell-units {level=3}
@thm:mrdp-pell-solutions の 2 番目の証明を与えてください。 $\mathbb{N}^2$ の解 $(x, y) \ne (1, 0)$ に $x + y \sqrt{d} \ge a + \sqrt{d}$ があることを示します。次に、$x + y \sqrt{d}$ が $\varepsilon = a + \sqrt{d}$ のある区間 $[\varepsilon^n, \varepsilon^{n + 1})$ 内にあることを示し、$\varepsilon^n$ で割ります。
:::

::: exercise exr:mrdp-gcd-y {level=3}
任意の $a \ge 2$ のペル シーケンスに対して $\gcd(y_m, y_n) = y_{\gcd(m, n)}$ を表示します。
:::

::: exercise exr:mrdp-infinitely-many {level=3}
$\mathbb{N}$ では、整数係数を持つ多項式の解が無限にあるかどうかを決定するアルゴリズムがないことを示します。
:::

::: exercise exr:mrdp-positive {level=3}
整数係数をもつ多項式の解が正の整数であるかどうかを決定するアルゴリズムがないことを示します。
:::

::: exercise exr:mrdp-matiyasevich1970 {level=4 source=matiyasevich1970}
マティアセビッチはフィボナッチ数$F_0 = 0$、$F_1 = 1$、$F_{n + 2} = F_{n + 1} + F_n$を使用しました。 $F_{n + 1}^2 - F_{n + 1} F_n - F_n^2 = (-1)^n$ と、$y^2 - xy - x^2 = \pm 1$ と $x \le y$ の $\mathbb{N}$ の解がペア $(F_n, F_{n + 1})$ であることを示します。次に、$F_n^2 \mid F_m$ が $n \ge 3$ の $F_n \mid m$ を意味することを示します。
:::

::: exercise exr:mrdp-davis1973 {level=3 source=davis1973}
デイビスは、$p > 1$ と $\gcd((p - 1)!, p) = 1$ から素数がディオファンティーンであることを証明しました。これを@prop:mrdp-binomialで実行します。 $p$ と $p + 2$ を両方とも素数とする $p$ の集合がディオファンティンであることを示します。なぜこれで双子素数が無限にあるかどうかが決まらないのでしょうか?
:::

::: exercise exr:mrdp-compute {level=2 compute=true}
Go パッケージ `examples/F5/dioph` を使用します。

1. $2 \le a \le 20$ に対して `CheckPell(a, 50)` を実行します。 @prop:mrdp-congruences のどの部分をチェックしますか?
2. 入力 $0, 2, \dots, 10$ および `Check` を使用して、`EvenNormal` で `Arithmetize` を実行し、それぞれの結果を取得します。 $s$ は $x$ にどのように依存しますか?
3. 入力 $4$ の $R_1$ の 1 桁を変更し、`Check` を実行します。どの条件が失敗しますか?
:::

::: exercise exr:mrdp-lean {level=2 lean=true}
Lean with Mathlib で、`(26 : ℤ) ^ 2 - 3 * 15 ^ 2 = 1` を `norm_num` で証明します。次に、`Pell.pell_eq` を使用して、`Pell.xn` および `Pell.yn` と $a = 2$ の各ペアの同一性 $x_n^2 - 3 y_n^2 = 1$ を証明します。
:::

::: lean exr:mrdp-lean
:::
