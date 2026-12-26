---
title: 目標
---

主定理の一方向は簡単です。つまり、多項式を探索できます。このセクションではそれを証明し、その逆を述べ、その逆が証明に値する結果を導き出します。

## ディオファントス集合は c.e.

::: theorem thm:mrdp-ce (Diophantine sets are c.e.) {lean="none: Mathlib has no proof that Diophantine sets are computably enumerable"}
すべてのディオファントス セット $S \subseteq \mathbb{N}^n$ は c.e.です。
:::

::: proof
$p(a, x) = 0$ で $S$ を定義します。関係 $p(a, x) = 0$ は決定可能です。$p$ を評価します。したがって、$S$ は決定可能な関係の投影であり、c.e. です。 @prop:cenum-projection により、ペアリング機能 (@alg:rgm-pair) を介して使用されます。
:::

プログラムは、成長ボックス内を検索することで、$S$ を直接リストできます。

::: algorithm alg:mrdp-search (ディオファントス集合のリスト)
入力: 多項式 $p(a, x_1, \dots, x_k)$ および制限された $H$。

1. $h = 0, 1, \dots, H$ の場合: $(a, x)$ と $\max(a, x_1, \dots, x_k) = h$ の各タプルについて、$p(a, x) = 0$ と $a$ がまだリストされていない場合は、$a$ をリストします。
:::

```go file=examples/F5/dioph/search.go region=search
for h := 0; h <= H; h++ {
    forTuples(v, h, 0, false, func() { // max(a, x) = h
        if !seen[v[0]] && e.Zero(v[0], v[1:]) {
            seen[v[0]] = true
            out = append(out, v[0])
        }
    })
}
```

$H$ が $p(a, x) = 0$ の 1 つのソリューション $x$ の $\max(a, x_1, \dots, x_k)$ に到達すると、各 $a \in S$ がリストされるため、検索では無制限に $S$ がリストされます。テストは、@sec:mrdp-problem の合成および非正方形の方程式に対して `Search` と $H = 30$ を実行し、$19$ 合成および $30$ までの $25$ の非正方形を見つけます。

## MRDP 定理

::: theorem thm:mrdp-mrdp (Matiyasevich, Robinson, Davis, Putnam) {lean="none: the proof needs the arithmetization of runs and the bounded quantifier theorem, which this library has not stated yet"}
セット $S \subseteq \mathbb{N}^n$ は、それが c.e. である場合に限り、ディオファンティンです。
:::

これは **MRDP 定理**です。一方の方向は @thm:mrdp-ce であり、@sec:mrdp-theorem はもう一方の方向を証明します。 @thm:ginc-ce-sigma-one を強化します。 set は、有界の量化子をまったく持たない多項式によって定義されます。ここで 4 つの結果が導き出されます。

::: theorem thm:mrdp-tenth (Hilbert's tenth problem is unsolvable) {lean="none: the proof needs the theorem of Matiyasevich, Robinson, Davis and Putnam, which this library has not stated yet"}
整数係数を持つ多項式 $p(x_1, \dots, x_k)$ の場合、$p = 0$ の解が $\mathbb{N}^k$ にあるかどうかを決定するアルゴリズムはありません。 $\mathbb{Z}^k$ に解があるかどうかを決定するアルゴリズムはありません。
:::

::: proof
$K$ は c.e.です。 (@prop:cenum-k-ce) したがって、@thm:mrdp-mrdp によって、$p(e, x) = 0$ が $\mathbb{N}$ に解を持っているとき、正確に $e \in K$ を伴う $p(a, x)$ が存在します。 $\mathbb{N}$ に関するヒルベルト問題の方法を $p(e, x)$ に適用すると、@thm:halt-halting に対して $K$ が決定されます。 @sec:mrdp-problem の削減により、これが $\mathbb{Z}$ に引き継がれます。
:::

証明によりさらに多くのことがわかります。$e$ が与えられた場合、$p(e, x) = 0$ が解けるかどうかをアルゴリズムが決定しない単一の多項式 $p(e, x)$ です。

多項式 $U(e, a, x_1, \dots, x_\nu)$ は、集合 $\{ a : U(e, a, x) = 0 \text{ for some } x \}$ ($e = 0, 1, 2, \dots$ の場合) がまさに $\mathbb{N}$ のディオファントス部分集合である場合、**普遍ディオファントス方程式** です。 1 つ存在します。関係 $\{ (e, a) : P_e \text{ halts on } a \}$ は c.e.です。 @thm:halt-universal によって定義されるため、@thm:mrdp-mrdp によって、それはいくつかの $U(e, a, x) = 0$ によって定義され、$e$ でのそのセクションは $W_e$ になります。したがって、各 $W_e$ はディオファンティンです。各ディオファントス セットは c.e. です。 @thm:mrdp-ce によるので、一部の $e$ では $W_e$ になります。 Matiyasevich は 1975 年に、[@matiyasevich1993] という莫大な学位を犠牲にして、未知の $\nu = 9$ で十分であることを示しました。ジョーンズはそのような方程式を書き出しました。その中には、未知数が $9$ のものが 1 つ、未知数が $58$ で次数が $4$ のものが 1 つあります。

::: proposition prop:mrdp-primes (A polynomial for the primes) {lean="none: the proof needs the Diophantine form of factorials, which this library has not stated yet"}
$\mathbb{N}^k$ の正の値が正確に素数である整数係数を持つ多項式 $q(x_1, \dots, x_k)$ があります。
:::

::: proof
素数は決定可能なセットを形成するため、c.e. 1 つと、@thm:mrdp-mrdp によって、ある $x$ の $p(a, x) = 0$ のとき、正確に $a$ 素数を持つ $p$ があります。 $q(a, x) = a \, (1 - p(a, x)^2)$にしましょう。ここで、$p(a, x) = 0$、$q = a$、素数。他には$p^2 \ge 1$と$q \le 0$。
:::

トリックはパットナムの[@putnam1960]です。ジョーンズ、佐藤、和田、ウィーンズは、そのような多項式 [@jones1976] を書き留めました。これには、未知数 $a, \dots, z$、次数 $25$、および形式 $(k + 2)(1 - \alpha_1^2 - \cdots - \alpha_{14}^2)$ があり、$\alpha_1 = 0, \dots, \alpha_{14} = 0$ は @fig:mrdp-primes の $14$ 方程式です。それらは、$k + 2$ が素数である場合に、他の $25$ 未知数の一部の値に対して正確に当てはまります。

::: figure fig:mrdp-primes {fig=f5-mrdp-primes width=1.0}
ジョーンズ、佐藤、和田、ウィーンズの $14$ 方程式。未知数 $k$ は固定されており、すべての $14$ 方程式が他の未知数に共通の解を持っている場合、$k + 2$ は正確に素数になります。方程式 $4$ ～ $8$ および $10$ (カラー) は、@sec:mrdp-pell のペル形式 $D y^2 + 1 - x^2 = 0$ を持ち、$12$ ～ $14$ は、@prop:mrdp-congruences のパート 3 の形式の合同式です。
:::

最後の結果は証明に関するものです。 $p = 0$ が $\mathbb{N}$ に解を持たないような多項式 $p(x_1, \dots, x_k)$ がありますが、$\mathsf{PA}$ は、自然係数を持つ $p = p^+ - p^-$ という文 $\forall x \, \neg (p^+(x) = p^-(x))$ を証明しません。 @thm:mrdp-tenth の証明のように、$K$ を $p(e, x)$ とします。 $\mathsf{PA}$ が $\forall x \, \neg (p^+(\bar{e}, x) = p^-(\bar{e}, x))$ を証明する $e$ の集合 $T$ は c.e. by @thm:cenum-theories。 $\mathsf{PA}$ は $\mathfrak{N}$ で true なので、$T \subseteq \overline{K}$ になります。 $\overline{K}$ は C.E ではないため、 (@prop:cenum-k-ce)、一部の$e \in \overline{K}$は$T$にありません。

ハード方向の証明には 4 つのステップ (@fig:mrdp-opening) があります。 @sec:mrdp-pell は $x^2 - (a^2 - 1) y^2 = 1$ の解決策を研究します。 @sec:mrdp-exponential は、$m = n^k$ がディオファンティンであることを示すためにそれらを使用します。 @sec:mrdp-bounded は有界普遍量化子を削除し、@sec:mrdp-theorem はステップをまとめます。

::: check chk:mrdp-goal
1. ディオファントス集合の補集合は常にディオファントスですか?
2. パトナムのトリックでは、なぜ $q$ に $a$ という因数があるのでしょうか?
3. @thm:mrdp-tenth の証明では、なぜ $\mathbb{N}$ で解を扱うだけで十分なのでしょうか?
:::
