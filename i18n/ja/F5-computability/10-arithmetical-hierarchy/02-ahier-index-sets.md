---
title: 階層内のインデックスセット
---

第 8 章では、$\mathrm{Tot}$、$\overline{\mathrm{Tot}}$、および $\mathrm{Fin} = \{ e : W_e \text{ is finite} \}$ が c.e. ではないことを示しました。 (@prop:cenum-tot)。このセクションではそれらのレベルを見つけます。

::: definition def:ahier-complete (コンプリートセット)
$\Gamma$ を $\Sigma_n$ または $\Pi_n$ とします。 $\Gamma$ のセット $A$ は、$\Gamma$ のすべての $B$ に対して $B \le_m A$ であれば **$\Gamma$-complete** です。
:::

::: lean def:ahier-complete
:::

@exr:rice-k-complete により、$K$ は $\Sigma_1$-complete であるため、$\overline{K}$ は $\Pi_1$-complete になります。 $\mathrm{Cof} = \{ e : W_e \text{ is cofinite} \}$では、
$$ \begin{aligned} e \in \mathrm{Tot} &\iff \forall x \, \exists s \, T(e, x, s), \\ e \in \mathrm{Fin} &\iff \exists n \, \forall x \, \forall s \, (x < n \vee \neg T(e, x, s)), \\ e \in \mathrm{Cof} &\iff \exists n \, \forall x \, \exists s \, (x < n \vee T(e, x, s)). \end{aligned} $$
したがって、$\mathrm{Tot}$ は $\Pi_2$、縮小後の $\mathrm{Fin}$ は $\Sigma_2$、$\mathrm{Cof}$ は $\Sigma_3$ となります。

::: theorem thm:ahier-tot (Totality is $\Pi_2$-complete) {lean="none: the proof is long and is left to a later pass"}
$\mathrm{Tot}$ は $\Pi_2$ 完全版です。したがって、$\overline{\mathrm{Tot}}$ は $\Sigma_2$ 完全です。
:::

::: proof
$A$ を $\Pi_2$ とし、$x \in A \iff \forall y \, \exists z \, R(x, y, z)$ と $R$ を決定可能とします。部分関数 $\psi(x, y) = \mu z \, R(x, y, z)$ は計算可能です。 s-m-n 定理 (@thm:halt-smn) により、$\varphi_{f(x)}(y) \simeq \psi(x, y)$ を含む合計計算可能な $f$ が存在します。すると、$\varphi_{f(x)}$ は $x \in A$ のときの合計なので、$f$ 経由の $A \le_m \mathrm{Tot}$ になります。
:::

@fig:ahier-tot は $R(x, y, z) \iff x \cdot z = y$ で証明を実行します。

::: figure fig:ahier-tot {fig=f5-ahier-tot width=1.0}
行 $x$ は、$y = 0, \dots, 7$ の $\varphi_{f(x)}(y)$ を示し、$x \cdot z = y$ を伴う最小の $z$ を示します。 $x = 1$ の場合、すべての検索が終了します。 $x = 0$ と $x = 2$ の場合、$y = 1$ での検索は終わりません。
:::

::: proposition prop:ahier-fin (Finiteness is $\Sigma_2$-complete) {lean="none: the proof is long and is left to a later pass"}
$\mathrm{Fin}$ は $\Sigma_2$ 完全、$\overline{\mathrm{Fin}}$ は $\Pi_2$ 完全です。
:::

::: proof
$A$ を $\Sigma_2$ とし、$x \in A \iff \exists y \, \forall z \, R(x, y, z)$ と $R$ を決定可能とします。 s-m-n 定理により、入力 $n$ の $P_{g(x)}$ が、順番に $y = 0, 1, \dots, n$ を検索し、$\neg R(x, y, z)$ を含む $z$ を検索し、すべての検索が終了したときに停止する、計算可能な合計 $g$ が存在します。つまり、$\forall y \le n \, \exists z \, \neg R(x, y, z)$ のときはちょうど $n \in W_{g(x)}$ になります。

$x \in A$ の場合は、$y_0$ を $\forall z \, R(x, y_0, z)$ と組み合わせます。 $n \ge y_0$ の場合、$y_0$ の検索は決して終わることがないため、$W_{g(x)} \subseteq \{ 0, \dots, y_0 - 1 \}$ は有限です。 $x \notin A$ の場合、すべての $y$ には $\neg R(x, y, z)$ を含む $z$ があるため、$W_{g(x)} = \mathbb{N}$ になります。したがって、$x \in A \iff g(x) \in \mathrm{Fin}$。
:::

::: proposition prop:ahier-cof (Cofiniteness) {lean="none: the proof is long and is left to a later pass"}
$\mathrm{Cof}$ は $\Sigma_3$ 完全版です。
:::

上記のフォームでは、$\mathrm{Cof}$ を $\Sigma_3$ に置きます。すべての $\Sigma_3$ セットが段階的に $W_{g(x)}$ を構築することになるという証拠。 [@soare2016]を参照してください。 $\mathrm{Tot}$ が $\Sigma_2$ ではないことには、階層が適切である必要があります (@sec:ahier-post)。

::: check chk:ahier-index-sets
1. 量化子を使用して $E = \{ e : W_e = \emptyset \}$ を記述します。そのレベルはどのくらいですか?
2. @prop:ahier-fin の証明で、$y$ と $z$ がすべて false の場合、$W_{g(x)}$ は何ですか?
3. @thm:ahier-tot の証明では、$\mathrm{Tot}$ も $\Sigma_2$-complete であることが示されないのはなぜですか?
:::
