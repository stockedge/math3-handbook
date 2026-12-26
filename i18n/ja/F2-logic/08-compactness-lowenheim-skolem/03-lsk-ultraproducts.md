---
title: ウルトラプロダクツ
---

@thm:lsk-compactness の証明では、導出により $T$ のモデルが見つかりますが、モデルは示されません。このセクションでは、$T$ の有限サブセットのモデルからモデルを構築します。このツールはウルトラプロダクトです。ツールは多くの構造を取り、与えられた構造の「ほとんど」を保持するときに文が保持される 1 つの構造を形成します。第 2 章の限外濾過器は、「ほとんど」が何を意味するかを述べています。私たちが使用する限外フィルター補題は選択公理の形式であり、このセクションでは選択公理を自由に使用します。

自由変数が $x_1, \dots, x_n$ の間にある式の場合は、$\varphi(x_1, \dots, x_n)$ と書きます。構造体 $\mathfrak{A}$ の要素 $a_1, \dots, a_n$ の場合、割り当て $s$ の場合は $\mathfrak{A} \models \varphi[s]$、各 $k$ については $s(x_k) = a_k$ の場合は $\mathfrak{A} \models \varphi[a_1, \dots, a_n]$ と書きます。一致補題 (@thm:fol-coincidence) により、他の変数の $s$ の値は重要ではありません。この章の残りの部分ではこの表記を使用します。

## ウルトラフィルターのセット

$I$ を空ではないセットとする。 *$I$ のウルトラフィルター* は、$I$ (@def:bool-ultrafilter) のすべてのサブセットのブール代数 $\mathcal{P}(I)$ のウルトラフィルターです。 @def:bool-filter および @prop:bool-ultrafilter-char により、$I$ のサブセットのセット $U$ は、次の場合に限り、$I$ の限外フィルターになります。

1. $I \in U$ および $\emptyset \notin U$;
2. $X \in U$ および $Y \in U$ の場合は、$X \cap Y \in U$。
3. $X \in U$ および $X \subseteq Y \subseteq I$ の場合は、$Y \in U$。
4. $X \subseteq I$、$X \in U$、または $I \setminus X \in U$ ごとに。

$X \in U$ を「$X$ が大きい」と読みます。パート 1 と 2 によると、$X$ と $I \setminus X$ は両方とも大きくありません。 @prop:bool-ultrafilter-char のパート 3 により、$X \cup Y$ が大きい場合は、$X$ または $Y$ が大きくなります。各 $i_0 \in I$ のセット $\{X \subseteq I : i_0 \in X\}$ は限外フィルターであり、$i_0$ の *主要* 限外フィルターです。 $\{i_0\} \in U$ の場合、$U$ は $i_0$ の主要な限外フィルターです。実際、$X \cap \{i_0\} \in U$ は空ではないため、セット $X \in U$ は $\{i_0\}$ と一致します。 $i_0$ を含むセットには $\{i_0\}$ が含まれるため、パート 3 により、$U$ に含まれます。$U$ の有限セットは、有限個のセット $\{i\}$ の和集合であるため、これらの 1 つが $U$ に含まれます。したがって、主でない限外フィルターには有限セットが含まれず、パート 4 までに、有限の補数を持つ各セットが含まれます。第 2 章の終わりでは、そのような限外フィルターが各無限セットに存在することが示されました。次の補助定理は、必要な限外フィルターを示します。

::: lemma lem:lsk-fip (ファミリを含むウルトラフィルター)
$\mathcal{X}$ を、$\mathcal{X}$ の有限多数のメンバーと $k \geq 1$ の各交差 $X_1 \cap \dots \cap X_k$ が空でないような、$I$ のサブセットのセットとする。次に、$I$ に $\mathcal{X} \subseteq U$ を備えたウルトラフィルター $U$ があります。
:::

::: proof
$G$ を、一部の $k \geq 1$ および $X_1, \dots, X_k \in \mathcal{X}$ の $Y = I$ または $Y \supseteq X_1 \cap \dots \cap X_k$ など、$I$ のサブセット $Y$ のセットとする。次に、$G$ は $\mathcal{P}(I)$ のフィルターです。これには $I$ が含まれており、スーパーセットの下で閉じられています。また、$Y \supseteq X_1 \cap \dots \cap X_k$ と $Y' \supseteq X'_1 \cap \dots \cap X'_l$ の場合、$Y \cap Y'$ には、すべての $X_j$ と $X'_j$ の共通部分が含まれます。このような交差点はそれぞれ空ではないため、これは適切です。限外フィルター補題 (@thm:bool-ultrafilter-lemma) により、$G$ は限外フィルター $U$ および $\mathcal{X} \subseteq G \subseteq U$ に含まれます。
:::

::: lean lem:lsk-fip
:::

## 構造の究極の産物

$(\mathfrak{A}_i)_{i \in I}$ を、ユニバース $A_i$ を持つ $\mathcal{L}$ 構造のファミリーとする。 *製品* $\prod_{i \in I} A_i$ は、$I$ 上の関数 $a$ と、各 $i$ の $a(i) \in A_i$ のセットです。 $I$ は、列 $i$ に $\mathfrak{A}_i$ がある一連の列と考えてください。積の要素 $a$ は、各列で 1 つの要素 $a(i)$ を選択します。製品内の式 $\varphi(x_1, \dots, x_n)$ および $a_1, \dots, a_n$ については、次のようにします。
$$ \| \varphi[a_1, \dots, a_n] \| = \{ i \in I : \mathfrak{A}_i \models \varphi[a_1(i), \dots, a_n(i)] \} $$
$\varphi$ が保持される列のセットになります。

::: definition def:lsk-ultraproduct (ウルトラプロダクト)
$U$ を $I$ の限外フィルターにします。 $a, b \in \prod_{i \in I} A_i$の場合、$\{i \in I : a(i) = b(i)\} \in U$の場合は$a \sim_U b$とし、$a$のクラスの場合は$[a]$と書きます。 **ウルトラ製品** $\prod_{i \in I} \mathfrak{A}_i / U$ は、ユニバース $A = \{[a] : a \in \prod_{i \in I} A_i\}$ を備えた $\mathcal{L}$ 構造の $\mathfrak{A}$ であり、次のとおりです。

1. $c^{\mathfrak{A}} = [a]$、各 $i$ は $a(i) = c^{\mathfrak{A}_i}$。
2. $f^{\mathfrak{A}}([a_1], \dots, [a_n]) = [b]$、各 $i$ は $b(i) = f^{\mathfrak{A}_i}(a_1(i), \dots, a_n(i))$。
3. $\| R(x_1, \dots, x_n)[a_1, \dots, a_n] \| \in U$のときは$([a_1], \dots, [a_n]) \in R^{\mathfrak{A}}$。

すべての $\mathfrak{A}_i$ が 1 つの構造 $\mathfrak{B}$ である場合、ウルトラプロダクトは *ウルトラパワー* $\mathfrak{B}^I / U$ です。
:::

::: lean def:lsk-ultraproduct
:::

関係$\sim_U$は同値関係です。 $I \in U$ 以来帰納的であり、その形状は対称的です。 $\{i : a(i) = b(i)\} \cap \{i : b(i) = c(i)\} \subseteq \{i : a(i) = c(i)\}$ 以降、パート 2 と 3 によって推移的になります。定義は代表者の選択には依存しません。 $k = 1, \dots, n$ の $a_k \sim_U a'_k$ の場合、すべての $k$ の $a_k(i) = a'_k(i)$ である列のセットは、$n$ の大きなセットの共通部分になるため、サイズが大きくなります。これらの列では、パート 2 の 2 つの辺が一致し、パート 3 の 2 つの辺も一致します。したがって、パート 2 の 2 つの値は等しく、リストのパート 3 によると、パート 3 の 2 つのセットは両方とも大きいか、または両方とも大きくありません。

$U$ が $i_0$ の主限外フィルターである場合、$a \sim_U b$ は $a(i_0) = b(i_0)$ を意味し、超積は $\mathfrak{A}_{i_0}$ と同形です。したがって、主要ではない限外フィルターのみが新しい構造を与えます。 @fig:lsk-ultraproduct は列を示します。

::: figure fig:lsk-ultraproduct {fig=f2-lsk-ultraproduct width=0.95}
ウルトラプロダクト。 $\mathfrak{A}_0, \mathfrak{A}_1, \mathfrak{A}_2, \dots$ の構造が柱状に立っています。 Ultraproduct の要素 $[a]$ は、各列の要素を 1 つ選択します。 2 つの選択肢が大規模な列セットで一致する場合、同じ要素に名前を付けます。文 $\sigma$ は、一部の列では true ですが、他の列では false になります。それが真である列はセット $\| \sigma \|$ を形成し、このセットが $U$ にあるとき、$\sigma$ は正確に Ultraproduct に保持されます。
:::

::: example ex:lsk-ultrapower-n (自然数の超能力)
$U$ を主ではない $\mathbb{N}$ のウルトラフィルターとし、$\mathfrak{M} = \mathfrak{N}^{\mathbb{N}} / U$ を @sec:lsk-uses の構造 $\mathfrak{N}$ のウルトラパワーとします。 $\mathfrak{M}$ の要素は、自然数列 $(a(0), a(1), a(2), \dots)$ のクラスです。 $\mathfrak{M}$ の数値 $\bar{n}$ の値は、@def:lsk-ultraproduct のパート 1 とパート 2 による定数シーケンス $(n, n, n, \dots)$ のクラスです。 $d = [(0, 1, 2, 3, \dots)]$にしましょう。各 $n$ について、列 $i$ と $n < i$ のセットは有限の補数を持つため、$U$ および $\bar{n}^{\mathfrak{M}} <^{\mathfrak{M}} d$ にあります。したがって、@prop:lsk-nonstandard-n の要素 $c$ と同様に、$d$ はすべての数字の上にあります。次の定理は、$\mathfrak{M}$ が $\operatorname{Th}(\mathfrak{N})$ のモデルであることを示します。
:::

## ウォシュの定理

項の値は列ごとに計算されます。 $t(x_1, \dots, x_n)$ を用語とし、$\mathfrak{A} = \prod_{i \in I} \mathfrak{A}_i / U$ とします。次に、$[a_1], \dots, [a_n]$ での $\mathfrak{A}$ の $t$ の値は $[b]$ です。ここで、$b(i)$ は、$a_1(i), \dots, a_n(i)$ での $\mathfrak{A}_i$ の $t$ の値です。これに、@def:lsk-ultraproduct のパート 1 と 2 からの $t$ の帰納が続きます。次の定理が示すように、式は限外濾過器によって決まります。

::: theorem thm:lsk-los (Łoś)
$U$ を $I$ の限外フィルターとし、$\mathfrak{A} = \prod_{i \in I} \mathfrak{A}_i / U$ を式とし、$\varphi(x_1, \dots, x_n)$ を式とします。すべての $a_1, \dots, a_n \in \prod_{i \in I} A_i$ について、
$$ \mathfrak{A} \models \varphi[[a_1], \dots, [a_n]] \quad \text{if and only if} \quad \| \varphi[a_1, \dots, a_n] \| \in U . $$
特に、文 $\sigma$ は、$\{i \in I : \mathfrak{A}_i \models \sigma\} \in U$ の場合に限り、$\mathfrak{A}$ で true になります。
:::

@thm:lsk-los を **Łoś の定理** と呼びます。 $a_1, \dots, a_n$ の場合は $\vec{a}$、$[a_1], \dots, [a_n]$ の場合は $[\vec{a}]$ と書きます。

::: proof
$\varphi$ の接続詞と数量詞の数に関する帰納法による。

1. 原子式。 $\| \bot \| = \emptyset \notin U$、$\mathfrak{A}$ では $\bot$ は false です。 $t = u$ の場合、$[\vec{a}]$ での $t$ と $u$ の値は $[b]$ と $[b']$ で、$b(i)$ と $b'(i)$ は列 $i$ の値です。したがって、$\{i : b(i) = b'(i)\} \in U$ の場合に限り、$\mathfrak{A} \models (t = u)[[\vec{a}]]$ となり、このセットは $\| (t = u)[\vec{a}] \|$ になります。 $R(t_1, \dots, t_m)$ の場合、同じ引数で @def:lsk-ultraproduct のパート 3 が使用されます。
2. $\neg \varphi$。帰納法の仮説によれば、$\| \varphi[\vec{a}] \| \notin U$ の場合に限り、$\mathfrak{A} \models \neg \varphi[[\vec{a}]]$。プロパティのリストのパート 1 とパート 4 により、これは、その補数 $\| \neg \varphi[\vec{a}] \|$ が $U$ にある場合にのみ当てはまります。
3. $\varphi \wedge \psi$。 $\| (\varphi \wedge \psi)[\vec{a}] \| = \| \varphi[\vec{a}] \| \cap \| \psi[\vec{a}] \|$。パート 2 と 3 により、両方のセットが $U$ にある場合に限り、それは $U$ にあります。帰納法の仮説によれば、これは、$\mathfrak{A}$ が $\varphi$ と $\psi$ の両方を満たす場合にのみ当てはまります。
4. $\varphi \vee \psi$。 $\| (\varphi \vee \psi)[\vec{a}] \| = \| \varphi[\vec{a}] \| \cup \| \psi[\vec{a}] \|$。リストのパート 3 と @prop:bool-ultrafilter-char のパート 3 により、そのうちの 1 つが存在する場合に限り、2 つのセットの結合は $U$ に存在します。
5. $\exists y \, \varphi(\vec{x}, y)$。 $\mathfrak{A} \models \exists y \, \varphi[[\vec{a}]]$ だとします。次に、ある $b$ に対して $\mathfrak{A} \models \varphi[[\vec{a}], [b]]$、帰納の仮説により $\| \varphi[\vec{a}, b] \| \in U$ となります。このセットは $\| \exists y \, \varphi[\vec{a}] \|$ に含まれているため、$U$ に含まれます。逆に$X = \| \exists y \, \varphi[\vec{a}] \| \in U$とします。各 $i \in X$ については、$\mathfrak{A}_i \models \varphi[\vec{a}(i), b(i)]$ を持つ $b(i) \in A_i$ を選択し、$i \notin X$ については、$b(i)$ を $A_i$ の任意の要素にします。次に $X \subseteq \| \varphi[\vec{a}, b] \|$ なので、このセットは $U$ になり、帰納法仮説により $\mathfrak{A} \models \varphi[[\vec{a}], [b]]$ になります。ということで$\mathfrak{A} \models \exists y \, \varphi[[\vec{a}]]$。

$\varphi \to \psi$、$\varphi \leftrightarrow \psi$、$\forall y \, \varphi$ のケースは類似しており、@exr:lsk-los-forall はそれらを要求します。定理の最後の文は $n = 0$ の場合です。
:::

::: lean thm:lsk-los
:::

@fig:lsk-los-step はケース 5 を示しています。証明内で選択を行う唯一の場所です。各列に 1 人の証人があり、これは選択公理の使用です。

::: figure fig:lsk-los-step {fig=f2-lsk-los-step width=0.9}
Łoś の定理における $\exists y \, \varphi$ のステップ。大きなセット $X = \| \exists y \, \varphi[\vec{a}] \|$ の各列 $i$ で、証人 $b(i)$ が選択されます (黒点)。 $X$ の外側の要素 $b(i)$ は任意です (白丸)。ウルトラ積の要素 $[b]$ は、$X$ のすべての列で $\varphi$ が成立するため、$\varphi$ と $[\vec{a}]$ を満たします。
:::

超強力な $\mathfrak{B}^I / U$ の場合、文はすべての列に保持されるか、まったく保持されません。したがって、ウルトラパワーは $\mathfrak{B}$ が満たす文を正確に満たします。 @ex:lsk-ultrapower-n の超強力な $\mathfrak{M}$ は、あらゆる数値を上回る要素を備えた $\operatorname{Th}(\mathfrak{N})$ のモデルです。派生もコンパクトさも一切使用せずに構築された非標準モデルです。

## ウルトラプロダクツのコンパクトさ

::: corollary cor:lsk-compactness-ultraproduct (ウルトラプロダクツによるコンパクトさ)
$T$ を文のセットとし、$T$ の各有限サブセットにモデルがあるとします。この場合、$T$ の有限部分集合のモデルの超積は、$T$ のモデルになります。
:::

::: proof
$I$ を $T$ の有限サブセットのセットとし、各 $\Delta \in I$ に対して $\Delta$ のモデル $\mathfrak{A}_\Delta$ を選択します。 $\sigma \in T$の場合は$X_\sigma = \{\Delta \in I : \sigma \in \Delta\}$とします。これらのセットの多くには共通のメンバー $\{\sigma_1, \dots, \sigma_k\} \in X_{\sigma_1} \cap \dots \cap X_{\sigma_k}$ があります。 @lem:lsk-fip には、各 $X_\sigma$ を含む $I$ 上の限外フィルター $U$ があります。 $\mathfrak{A} = \prod_{\Delta \in I} \mathfrak{A}_\Delta / U$にしましょう。 $\sigma \in T$、$\Delta \in X_\sigma$の場合、$\mathfrak{A}_\Delta$は$\Delta$のモデルなので、$\mathfrak{A}_\Delta \models \sigma$となります。したがって、$\{\Delta : \mathfrak{A}_\Delta \models \sigma\}$ には $X_\sigma$ が含まれており、$U$ 内にあります。 @thm:lsk-los、$\mathfrak{A} \models \sigma$による。
:::

この証明は導出を使用せず、あらゆる規模の言語で機能します。これは Mathlib がコンパクトであることの証明です。最初の証明で完全性定理が使用された場合に、限外フィルター補題を使用します。

## 見通し: 無限に小さい数字

$\mathfrak{R}$ を言語 $\{0, 1, +, -, \cdot, <\}$ の実数の順序付けフィールドとし、$U$ を主ではない $\mathbb{N}$ の限外フィルターとします。超強力な $\mathfrak{R}^{\mathbb{N}} / U$ は、$\mathfrak{R}$ が満たす各文を満たします。したがって、これは順序付けされたフィールドであり、その正の要素にはそれぞれ平方根があり、奇数次の各多項式には根があります。要素 $\varepsilon = [(1, \tfrac{1}{2}, \tfrac{1}{3}, \dots)]$ は正です。実数 $r > 0$ ごとに、列 $i$ と $\tfrac{1}{i + 1} < r$ のセットには有限の補数があるため、$\varepsilon$ は定数シーケンス $r$ のクラスの下にあります。したがって、$\varepsilon$ は無限に小さい正の数です。極限の代わりにそのような数値を使用する微積分は、非標準的な分析の対象となります。 N3 Real Analysis はそれについての見通しを提供します。

::: check chk:lsk-ultraproducts
1. $I = \{0, 1, 2\}$ にしましょう。 $I$ の各限外フィルターが主であることを示します。
2. @ex:lsk-ultrapower-n において、$[(0, 1, 0, 1, 0, 1, \dots)]$ は $\bar{0}^{\mathfrak{M}}$ または $\bar{1}^{\mathfrak{M}}$ と等しいですか? $\mathfrak{N}$ で正しい文は 2 つのうちどちらか一方を強制法しますか?
3. @cor:lsk-compactness-ultraproduct の証明において、なぜ $U$ を 1 つの有限サブセット $\Delta$ の主限外フィルターとして捉えることができないのでしょうか?
:::
