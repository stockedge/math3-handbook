---
title: 表現力
---

F2 は、すべての計算可能な関数は $\mathsf{Q}$ (@prop:inc-representability) で表現できると述べ、それに基づいて対角補題を構築しました。このセクションはそれを証明します。グラフの $\Sigma_1$ 定義だけでは十分ではありません。$\mathsf{Q}$ は、正しい $m$ に対して $\mathrm{Graph}_P(\bar{n}, \bar{m})$ を証明しますが、非標準モデルの要素を含む他のすべての $y$ も除外する必要があります。秘訣は最小限の証人を求めることであり、そのために $\mathsf{Q}$ は要素と数値を比較する必要があります。

式 $\exists v \, (v + x = y)$ には $x \preceq y$ と書きます。 $\mathfrak{N}$では$x \leq y$となります。変数 $v$ は左側にあり、@def:pa-robinson の公理 Q4 と Q5 は、理論外の $n$ に関する帰納法によって、右側の数値、すなわち各 $n$ の $\mathsf{Q} \vdash a + \bar{n} = S^n(a)$ を使用して計算できます。

::: lemma lem:ginc-order (Comparison with numerals) {lean="none: Mathlib has no proof system for first order logic"}
各 $n \in \mathbb{N}$:

1. $\mathsf{Q} \vdash x \preceq \bar{n} \to (x = \bar{0} \vee x = \bar{1} \vee \dots \vee x = \bar{n})$;
2. $\mathsf{Q} \vdash x \preceq \bar{n} \vee \bar{n} \preceq x$。
:::

::: proof
$\mathsf{Q}$ のモデルで作業し、$n$ で誘導を使用します。パート 1 の $n = 0$ については、$v + x = 0$ とします。 $x \neq 0$ の場合、Q3 によって $x = S(u)$、Q5 と Q1 によって $v + S(u) = S(v + u) \neq 0$ になります。ステップは$v + x = S(\bar{n})$とします。 $x = 0$ であれば完了です。それ以外の場合は $x = S(u)$、つまり第 2 四半期までに $S(v + u) = S(\bar{n})$ と $v + u = \bar{n}$ になります。仮説によれば、$u$ は $\bar{0}, \dots, \bar{n}$ の 1 つであるため、$x$ は $\bar{1}, \dots, \overline{n + 1}$ の 1 つになります。

パート 2 の場合、$n = 0$、Q4 までの $x + 0 = x$、つまり $\bar{0} \preceq x$。ステップとして、$x \preceq \bar{n}$ を想定します。次に、パート 1 による $x = \bar{k}$ と $k \leq n$、および @prop:pa-numerals による $\overline{n + 1 - k} + \bar{k} = \overline{n + 1}$ です。それ以外の場合は、$v + \bar{n} = x$。 $v = 0$ の場合は、$x = \bar{n}$ および $\bar{1} + x = \overline{n + 1}$。 $v = S(u)$なら$x = S^{n+1}(u) = u + \overline{n + 1}$、つまり$\overline{n + 1} \preceq x$。
:::

::: theorem thm:ginc-representability (Representability theorem) {lean="none: Mathlib has no proof system for first order logic"}
すべての合計計算可能な関数 $f : \mathbb{N}^k \to \mathbb{N}$ は $\mathsf{Q}$ で表現可能であり、すべての決定可能な集合 $R \subseteq \mathbb{N}^k$ (@def:inc-representable) も同様です。
:::

::: proof
$k = 1$ を取得してください。さらに入力しても何も変わりません。 @prop:ginc-graph、$f(n) = m$ は、有界 $\varphi(x, y, c, d, t)$ の場合は $\mathfrak{N} \models \exists c \, \exists d \, \exists t \, \varphi[n, m]$ となります。 $\theta(x, y, w)$ とする
$$ y < S(w) \wedge \exists c < S(w) \, \exists d < S(w) \, \exists t < S(w) \; \varphi(x, y, c, d, t) . $$
これは有界であり、$\theta(n, m, w)$ が一部の $w$ に対して成立し、その後、より大きなすべての $w$ に対して成立する場合、$f(n) = m$ となります。しましょう
$$ \psi(x, y) = \exists w \, \bigl( \theta(x, y, w) \wedge \forall z \, (z \preceq w \to \forall u \, (\theta(x, u, z) \to u = y)) \bigr) . $$
$n$ を修正し、$m = f(n)$ にし、$w_0$ が $\theta(n, m, w_0)$ を満たすようにします。

まず、$\mathsf{Q} \vdash \psi(\bar{n}, \bar{m})$と証人$\bar{w}_0$。文 $\theta(\bar{n}, \bar{m}, \bar{w}_0)$ は真であり、有界であるため、$\mathsf{Q}$ はそれを証明します (@prop:pa-delta-zero-absolute)。 $z \preceq \bar{w}_0$ の場合は、@lem:ginc-order による $j \leq w_0$ の $z = \bar{j}$。 $\theta(\bar{n}, u, \bar{j})$ の場合、$u < S(\bar{j})$、つまり $u = \bar{l}$ と $l \leq j$ by @prop:pa-numerals。 $l \neq m$ の場合、有界文 $\theta(\bar{n}, \bar{l}, \bar{j})$ は偽であり、$\mathsf{Q}$ はこれを反駁します。ということで$u = \bar{m}$。

2番目、$\mathsf{Q} \vdash \forall y \, (\psi(\bar{n}, y) \to y = \bar{m})$。 $\psi(\bar{n}, b)$ を $\mathsf{Q}$ のモデルで保持し、証人 $a$ を配置します。 @lem:ginc-order、$\bar{w}_0 \preceq a$、または $a \preceq \bar{w}_0$ による。最初のケースでは、$z = \bar{w}_0$ と $u = \bar{m}$ を選択し、次に $\bar{m} = b$ を選択します。 2 番目のケースでは、一部の $j \leq w_0$ の $a = \bar{j}$。次に、$\theta(\bar{n}, b, \bar{j})$ は $l \leq j$ で $b = \bar{l}$ を与え、$\theta(\bar{n}, \bar{l}, \bar{j})$ は true なので、$l = m$ になります。

決定可能な $R$ の場合、$\psi$ がその指標 $\chi_R$ を表すものとします。次に、$\mathsf{Q} \vdash \bar{0} \neq \bar{1}$ なので、$\psi(x, \bar{1})$ は $R$ を表します。
:::

したがって、F2 の対角補題 (@thm:inc-diagonal) とそれに基づいて構築されたすべてのものは、証明に基づいています。式 $\psi$ には、次のセクションのアイデアがすでに含まれています。以下にライバルのいない証人を求め、@lem:ginc-orderは$\mathsf{Q}$に両者を比較させます。

部分的な計算可能な関数の場合、同じ $\psi$ では得られる値が小さくなります。 $f(n)$ が定義されていない場合、$\mathsf{Q}$ は $\psi(\bar{n}, \bar{m})$ が存在しないことを証明しますが、それらを反論する必要もありません。

::: check chk:ginc-representability
1. なぜ $\mathsf{Q}$ は $a + \bar{2} = S(S(a))$ を証明するのでしょうか?同じ証明が $\bar{2} + a$ に対して必要なものは何でしょうか?
2. 証明では、なぜ $\theta$ に結合 $y < S(w)$ が含まれるのでしょうか?
3. $\mathsf{Q} \vdash x \preceq \bar{2} \vee \bar{3} \preceq x$ を表示するには、@lem:ginc-order を使用します。
:::
