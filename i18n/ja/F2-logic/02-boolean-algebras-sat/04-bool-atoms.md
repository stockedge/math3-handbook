---
title: 原子と有限ブール代数
---

$\mathcal{P}(X)$ では、各セットはその中の 1 要素セットの結合です。このセクションでは、各有限ブール代数の同じ構成要素を見つけて、有限ブール代数が隠れた累乗であることを証明します。

## 原子

::: definition def:bool-atom (アトム)
ブール代数 $B$ の **アトム** は要素 $a \neq 0$ であり、$b \leq a$ は $b = 0$ または $b = a$ を意味します。原子のセットを $\operatorname{At}(B)$ と書きます。
:::

::: lean def:bool-atom
:::

$\mathcal{P}(X)$ のアトムは $x \in X$ とのセット $\{x\}$ で、$\mathbf{2}$ のアトムは 1 です。 $V = \{p_1, \dots, p_n\}$ との $\mathcal{L}_V$ では、アトムは @thm:bool-normal-form の証明の論理積の $2^n$ クラス $[\mu_v]$ になります。それぞれは、$V$ 上の 1 つの割り当てによって満たされ、その下の式は、その割り当てによって満たされるか、または何も満たされません。 @fig:bool-cube は、$\mathcal{P}(\{a, b, c\})$ とその 3 つの原子を示します。

::: figure fig:bool-cube {fig=f2-bool-cube width=0.55}
立方体として描画されたブール代数 $\mathcal{P}(\{a, b, c\})$。最下位は $\varnothing$、最上位は $\{a, b, c\}$ です。 $A$から$A \cup \{x\}$までエッジが上がります。 3 つの原子 $\{a\}$、$\{b\}$、$\{c\}$ は第 1 レベルにあり、各要素はその下の原子の結合です。
:::

::: lemma lem:bool-atom-split (原子と補体)
$a$ を原子、$b$ を $B$ の要素とする。この場合、$a \leq b$ と $a \leq b'$ のうちの 1 つだけが当てはまります。 2 つの異なる原子 $a$ と $c$ には $a \wedge c = 0$ があります。
:::

::: proof
$a \wedge b \leq a$ 以降は、$a \wedge b = a$、その後 $a \leq b$、または $a \wedge b = 0$ になります。 2 番目のケースでは $a = a \wedge (b \vee b') = (a \wedge b) \vee (a \wedge b') = a \wedge b'$ なので、$a \leq b'$ になります。 $a \leq b \wedge b' = 0$以降、両方とも保持できません。 2 つの原子の場合、$a \wedge c \leq a$ なので、$a \wedge c$ は $0$ または $a$ になります。 $a$ の場合は $0 \neq a \leq c$、したがって $a = c$ になります。
:::

::: lean lem:bool-atom-split
:::

$B$ が有限で $b \neq 0$ の場合、いくつかの原子が $b$ の下にあります。$b$ の下にある有限個の非ゼロ要素のうち、その下に他の非ゼロ要素がないものを 1 つ選択します。

## 有限代数の表現

::: definition def:bool-homomorphism (ブール代数の準同型性)
**ブール代数の準同型**は、$h(a \vee b) = h(a) \vee h(b)$、$h(a \wedge b) = h(a) \wedge h(b)$、$h(a') = h(a)'$、$h(0) = 0$、および $h(1) = 1$ を含む関数 $h \colon B \to C$ です。同型写像は、全単射である準同型写像です。
:::

::: lean def:bool-homomorphism
:::

ド・モルガンの法則により、$a \vee b = (a' \wedge b')'$ 以降、$\wedge$ を保持し、補数となる関数は $\vee$ も保持します。 $0 = a \wedge a'$ と $1 = 0'$ なので、0 と 1 も維持されます。

::: theorem thm:bool-finite-representation (有限ブール代数)
$B$ を有限ブール代数とし、$A = \operatorname{At}(B)$ とします。関数 $h(b) = \{a \in A : a \leq b\}$ は、$B$ から $\mathcal{P}(A)$ への同型写像です。したがって、$B$ には $2^n$ 要素があり、$n$ は原子の数です。
:::

::: proof
各原子の $a$、$a \leq b \wedge c$ は、ちょうど $a \leq b$ と $a \leq c$ のとき、つまり $h(b \wedge c) = h(b) \cap h(c)$ です。 @lem:bool-atom-split、$h(b') = A \setminus h(b)$ による。したがって、$h$ は準同型です。

各 $b$ が $h(b)$ の原子の結合 $c$ であることを示します。 $h(b)$ の各原子は $b$ の下にあるため、$c \leq b$ になります。 $b \wedge c' \neq 0$ の場合、いくつかの原子 $a$ が $b \wedge c'$ の下にあります。次に、$a \leq b$、つまり $a \in h(b)$ と $a \leq c$。そして$a \leq c'$。これは @lem:bool-atom-split と矛盾します。つまり、$b \wedge c' = 0$、および $b = b \wedge (c \vee c') = b \wedge c$、つまり $b \leq c$ です。したがって、$b = c$、そして $h(b) = h(b_1)$ は $b = b_1$ を与えます: $h$ は単射です。

各 $S \subseteq A$ について、$b$ を $S$ の結合とします。 $S$ の各原子は $b$ の下にあります。原子 $a \notin S$ が $b$ より下にある場合、分配性により、$a = a \wedge b$ は要素 $a \wedge s$ と $s \in S$ の結合となり、それぞれの要素は @lem:bool-atom-split によって 0 となり、矛盾します。したがって、$h(b) = S$、および $h$ は全射です。
:::

::: lean thm:bool-finite-representation
:::

無限の場合は異なります。 $\mathbb{N}$ の有限および有限サブセットのブール代数には、アトム $\{n\}$ があります。同じ $h$ はそれを $\mathcal{P}(\mathbb{N})$ にマップしますが、偶数のセットは値ではない (@exr:bool-finite-cofinite) ため、上にはマップしません。そして、可算無限の $V$ の $\mathcal{L}_V$ には原子がまったくありません (@exr:bool-atomless)。

## 無料のブール代数

$V = \{p_1, \dots, p_n\}$ の場合、代数 $\mathcal{L}_V$ には $2^n$ の原子が含まれるため、@thm:bool-finite-representation により、$2^{2^n}$ の要素が含まれます。これらは、@prop:plf-truth-function-count の $2^{2^n}$ ブール関数と一致し、各要素はその下の原子の結合であり、@thm:bool-normal-form の DNF です。したがって、正規形定理は $\mathcal{L}_V$ の有限表現定理です。

各真理の割り当て $v$ は、準同型 $\mathcal{L}_V \to \mathbf{2}$、つまり $[\varphi] \mapsto \overline{v}(\varphi)$ を与えます。等価な数式は同じ値を持ち、真理値表による演算が維持されるため、これは明確に定義されています。逆の方向では、準同型射 $g \colon \mathcal{L}_V \to \mathbf{2}$ は代入 $v(p) = g([p])$ を与え、公式の帰納法により各 $\varphi$ に対して $g([\varphi]) = \overline{v}(\varphi)$ を与えます。したがって、$\mathbf{2}$ への準同型写像は真理の代入です。一般に、$V$ からブール代数 $C$ までの各関数は、ちょうど 1 つの準同型 $\mathcal{L}_V \to C$ まで拡張されます。このため、$\mathcal{L}_V$ は、$V$ 上の自由ブール代数と呼ばれます。

::: check chk:bool-atoms
1. 有限ブール代数が持つことができる要素の数は 6、8、16、24 のどれですか?
2. $\mathcal{P}(\{a, b, c\})$ の原子の結合として $\{a, c\}$ と書きます。
3. $a \in A$ が準同型であるとき、$h(A) = 1$ を持つマップ $\mathcal{P}(\{a, b\}) \to \mathbf{2}$ は正確ですか?
:::
