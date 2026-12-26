---
title: 平等
---

記号 $=$ は各一次言語に属し、各構造はそれを単位 (@def:fol-satisfaction) として読み取ります。したがって、接続詞のルールと同様に、そのルールはロジックに属します。ルールは 2 つだけで十分です。各項はそれ自体に等しい、そして、等しいものを等しいもので置き換えることができます。

::: definition def:fnd-equality-rules (平等のためのルール)
$t$ と $u$ を項、$x$ を変数、$\varphi$ を式とし、$t$ と $u$ が $x$ の代わりに使用できるようにします。

1. ルール ${=}\mathrm{I}$ には前提がなく、結論 $t = t$ はありません。
2. ルール ${=}\mathrm{E}$ は、$t = u$ と $\varphi[t/x]$ から $\varphi[u/x]$ を推測します。

$$ \dfrac{\phantom{t}}{t = t}\ {=}\mathrm{I} \qquad \dfrac{t = u \quad \varphi[t/x]}{\varphi[u/x]}\ {=}\mathrm{E} $$
These two rules are the **rules for equality**.
:::

::: lean def:fnd-equality-rules
:::

In ${=}\mathrm{E}$ the formula $\varphi$ marks with $x$ the places where $u$ replaces $t$. Other occurrences of $t$ may stay. @fig:fnd-equality は 1 つのステップを示しています。$y = z$ と $f(y) \cdot y = e$ から、$\varphi$ の式 $f(x) \cdot y = e$ を使用すると、ルールにより $f(z) \cdot y = e$ が得られます。 Only the leaf $y$ below $f$ changes.

::: figure fig:fnd-equality {fig=f2-fnd-equality width=0.95}
用語ツリーの 1 つのリーフの変更としてのルール ${=}\mathrm{E}$。式 $\varphi$ (ここでは $f(x) \cdot y = e$) では、変更されるリーフに $x$ があります。 Its two instances are $\varphi[y/x]$, the premise, and $\varphi[z/x]$, the conclusion. The second leaf $y$ is not marked in $\varphi$, so it stays.
:::

$\varphi$ の条件では、${\forall}\mathrm{E}$ と同様にキャプチャが除外されます。 From $x = y$ and $\forall y \, P(x)$, the formula $\varphi = \forall y \, P(z)$ with the marker $z$ would give $\forall y \, P(y)$. $y$ という用語は、$\varphi$ の $z$ の代わりに使用できないため、このステップは許可されません。これは正しいです。$\{0, 1\}$ と $P = \{0\}$ を含む構造では、$x = y = 0$ の下では、両方の前提条件が true であり、$\forall y \, P(y)$ は false です。

::: proposition prop:fnd-equality-derived (Symmetry, transitivity and congruence)
For all terms $t$, $u$, $v$, $t_1, \dots, t_n$ and $u_1, \dots, u_n$, each function symbol $f$ and each relation symbol $R$ of arity $n$:

1. $t = u \vdash u = t$;
2. $t = u, u = v \vdash t = v$;
3. $t_1 = u_1, \dots, t_n = u_n \vdash f(t_1, \dots, t_n) = f(u_1, \dots, u_n)$;
4. $t_1 = u_1, \dots, t_n = u_n, R(t_1, \dots, t_n) \vdash R(u_1, \dots, u_n)$。
:::

::: proof
Let $x$ be a variable that does not occur in the terms. For part 1, let $\varphi$ be $x = t$.次に、$\varphi[t/x]$ は $t = t$ であり、これは ${=}\mathrm{I}$ で与えられ、$\varphi[u/x]$ は $u = t$ になります。
$$ \dfrac{t = u \qquad \dfrac{\phantom{t}}{t = t}\ {=}\mathrm{I}}{u = t}\ {=}\mathrm{E} $$
For part 2, let $\varphi$ be $t = x$. $u = v$ と $\varphi[u/x]$ ($t = u$) から、ルールは $\varphi[v/x]$ ($t = v$) を与えます。パート 3 では、$f(t_1, \dots, t_n) = f(t_1, \dots, t_n)$ から ${=}\mathrm{I}$ で開始し、各ステップの右側の引数を 1 つ置き換えます。ステップ $i$ では、$t_i = u_i$ と式 $f(t_1, \dots, t_n) = f(u_1, \dots, u_{i-1}, x, t_{i+1}, \dots, t_n)$ を使用します。 After $n$ steps the right side is $f(u_1, \dots, u_n)$.その4は$R(u_1, \dots, u_{i-1}, x, t_{i+1}, \dots, t_n)$も前提の$R(t_1, \dots, t_n)$も同様です。ここの式には量化子がないため、各項は置換可能です。
:::

::: lean prop:fnd-equality-derived
:::

したがって、$=$ は関数と関係シンボルが尊重する等価関係であり、これについてルールで言えることはこれだけです。第 7 章ではこれを使用しています。$=$ をこの種の同値関係として最初に読み取り、次に同一にする構造を構築します。

## 一階微分

We can now collect the rules.

::: definition def:fnd-derivable (一階微分)
Let $\mathcal{L}$ be a first-order language. **一次導出**は、式が $\mathcal{L}$ の式であり、ステップが @fig:pnd-rule-chart、@def:fnd-forall-rules、@def:fnd-exists-rules、または @def:fnd-equality-rules のルールとその条件のインスタンスである @def:pnd-derivation の導出です。 Its open assumptions are those of @def:pnd-open-assumption.数式のセット $\Gamma$ と $\mathcal{L}$ の数式 $\varphi$ の場合、$\Gamma \vdash \varphi$ は、一次導出の結論 $\varphi$ とそのすべての未解決の仮定が $\Gamma$ にあることを意味します。
:::

::: lean def:fnd-derivable
:::

@fig:fnd-quantifier-rules は 6 つの新しいルールを示しています。 Induction on derivations (@lem:pnd-induction-derivations) works for first-order derivations, with one more case for each new rule. $\Gamma$ からの導出は、より大きな各集合からの導出であるため、弱化 (@prop:pnd-weakening) も同じ証明で成り立ちます。 @prop:pnd-move-assumption の証明では、条件がない ${\to}\mathrm{I}$ と ${\to}\mathrm{E}$ のみを使用するため、$\Gamma \vdash \varphi \to \psi$ の場合にのみ $\Gamma \cup \{\varphi\} \vdash \psi$ が使用されます。 Cut follows: from $\Gamma \vdash \varphi$ and $\Delta \cup \{\varphi\} \vdash \psi$ we get $\Delta \vdash \varphi \to \psi$, and ${\to}\mathrm{E}$ gives $\Gamma \cup \Delta \vdash \psi$. $\varphi$ の派生を葉 $\varphi$ に接ぎ木することも機能しますが、葉の下の状態が壊れる可能性があるため、このルートは問題を回避します。 The derived rules of Chapter 3, such as excluded middle (@prop:pnd-excluded-middle), hold for all first-order formulas.

::: figure fig:fnd-quantifier-rules {fig=f2-fnd-quantifier-rules width=0.95}
@fig:pnd-rule-chart のレイアウト内の $\forall$、$\exists$、$=$ のルールと、その下に各ルールの条件。 2 つの固有変数条件は色で表示されます。
:::

::: check chk:fnd-equality
1. $x = y \vdash f(f(x)) = f(f(y))$ と $t = u, u = v \vdash v = t$ を導出します。
2. Which formulas $\varphi$ give the step from $x = y$ and $R(x, x)$ to $R(x, y)$, and which give $R(y, y)$?
3. $\vdash \forall x \, \exists y \, (x = y)$を導き出します。
:::
