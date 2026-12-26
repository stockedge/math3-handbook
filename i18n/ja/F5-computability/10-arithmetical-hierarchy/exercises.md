---
title: 演習
---

::: exercise exr:ahier-place {level=1}
各セットを階層内のできるだけ低い位置に配置します。

1. 素数のセット。
2. $W_e$ が無限となるような $e$ のセット。
3. $\varphi_e(0) = 7$のような$e$のセット。
:::

::: exercise exr:ahier-one-quantifier {level=1}
$R$ を決定可能とします。 1 つの量化子を使用して $\forall x \, \forall y \, R(x, y, z)$ を記述します。できるだけ少ない数量詞を使用して $\exists x \, \forall y \, \forall z \, \exists w \, R(x, y, z, w)$ を記述し、そのレベルに名前を付けます。
:::

::: exercise exr:ahier-sigma-two {level=1}
$\Sigma_1$ はすべて $\Sigma_2$ に設定されますか?すべての $\Sigma_2$ セットは $\Sigma_1$ ですか?
:::

::: exercise exr:ahier-both {level=1}
$x \in A$ および $x + 1 \in A$ の場合は $1$ を出力し、それ以外の場合は $0$ を出力する Oracle プログラムを作成します。
:::

::: exercise exr:ahier-rec {level=2}
@thm:cenum-complement を使用して、$\{ e : W_e \text{ is decidable} \}$ が $\Sigma_3$ であることを示します。
:::

::: exercise exr:ahier-eq {level=2}
第 7 章と同様に、$\mathrm{Eq} = \{ \pi(a, b) : \varphi_a = \varphi_b \}$ とします。$\mathrm{Tot} \le_m \mathrm{Eq}$ によって、$\mathrm{Eq}$ が $\Pi_2$ 完全であることを示します。
:::

::: exercise exr:ahier-empty {level=2}
$E = \{ e : W_e = \emptyset \}$ が $\Pi_1$ 完全であることを示します。
:::

::: exercise exr:ahier-delta-two {level=2}
$A = \{ 2x : x \in K \} \cup \{ 2x + 1 : x \notin K \}$ にしましょう。 $A$ が $\Delta_2$ であり、$A$ がどちらでもないことを示します。共同研究者でもありません。
:::

::: exercise exr:ahier-once {level=2}
$A$ が c.e であることを示します。 $g(x, 0) = 0$、$\chi_A(x) = \lim_s g(x, s)$ を含む計算可能な合計 $g$ があり、各 $x$ の $s$ 内の $g(x, s)$ の変更が最大 1 つある場合に限ります。
:::

::: exercise exr:ahier-pairs-jump {level=2}
$A'_0 = \{ \pi(e, x) : \varphi^A_e(x) \downarrow \}$ にしましょう。 @prop:rice-k-k0 のように、$A' \le_1 A'_0$ と $A'_0 \le_1 A'$ を表示します。
:::

::: exercise exr:ahier-tot-jump {level=2}
$\mathrm{Tot} \equiv_T \emptyset''$ を表示します。
:::

::: exercise exr:ahier-two-changes {level=3}
$A$ には、@exr:ahier-once と同様に推測 $g$ がありますが、c.e が $A = C \setminus D$ である場合に限り、各 $x$ に対して最大 2 つの変更があることを示します。 $C$ と $D$ を設定します。このような $A$ が $\Delta_2$ であることを示します。
:::

::: exercise exr:ahier-low {level=3}
$A' \le_T \emptyset'$ の場合、セットされた $A$ はローになります。すべての決定可能なセットが低く、すべての低いセットが $\Delta_2$ であり、$\emptyset'$ が低くないことを示します。
:::

::: exercise exr:ahier-limit-direct {level=3}
ポストの定理を使わずに @thm:ahier-limit の ($3 \Rightarrow 2$) を証明します。$A$ に対する推測 $g$ から、オラクル $K$ を使用して $\chi_A$ を計算します。 $K$ に $\Sigma_1$ の質問を、順番に $s = 0, 1, 2, \dots$ に質問します。
:::

::: exercise exr:ahier-kleene1943 {level=4 source=kleene1943}
クLeanのルートは神託を回避する。各 $n \ge 1$ について、すべての $\Sigma_n$ セットが一部の $e$ に対して $\{ x : U_n(e, x) \}$ となるような $\Sigma_n$ 関係 $U_n(e, x)$ を見つけます。 $\Sigma_n \neq \Pi_n$ を表示するには、$\{ x : \neg U_n(x, x) \}$ を使用します。
:::

::: exercise exr:ahier-shoenfield1959 {level=4 source=shoenfield1959}
Shoenfield の制限補題: $B$ で計算可能な合計 $g$ に対して $\chi_A(x) = \lim_s g(x, s)$ である場合に限り、$A \le_T B'$ であることを示します。計算可能な合計 $h$ が $\chi_A(x) = \lim_s \lim_t h(x, s, t)$ である場合に限り、$A \le_T \emptyset''$ であると推定します。
:::

::: exercise exr:ahier-compute {level=2 compute=true}
Go パッケージ `examples/F5/hier` を使用します。

1. `KStats(500, 100000)` を実行します。 $K$ の推測の数が $1$ に達し、変更の数は何ですか、最後の変更はいつですか?
2. 最後に変更を加えるのはどのプログラムですか?停止時間を説明してください。
3. $s \le 60$ の場合は $P_{1298}$ で、$s \le 20$ の場合は `Three` で `GuessTot` を実行します。推測 $1$ で段階を数え、`Changes` で変化を数えます。
:::

::: exercise exr:ahier-lean {level=2 lean=true}
Lean with Mathlib で、コード `c : Nat.Partrec.Code` と `(c.eval 0).Dom` が c.e. を形成することを証明します。 `ComputablePred.halting_problem_re` および `ComputablePred.halting_problem` を使用して計算できないセット。これは階層内のどこに設定されますか?
:::

::: lean exr:ahier-lean
:::
