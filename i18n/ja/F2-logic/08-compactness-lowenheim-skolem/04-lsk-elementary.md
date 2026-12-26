---
title: 基礎基礎構造物
---

同型構造は同じ式 (@thm:fol-isomorphism-invariance) を満たします。このセクションでは、2 つの構造が一致するための弱い方法を検討します。 2 つの構造が同じ文を満たし、部分構造がそれ自身の要素を変数の値として持つ、より大きな構造と同じ式を満たす場合があります。これらの関係は、@sec:lsk-downward および @sec:lsk-upward のツールです。

## 初等同等性

::: definition def:lsk-elementary-equivalence (初等同等性)
2 つの $\mathcal{L}$ 構造 $\mathfrak{A}$ および $\mathfrak{B}$ は、$\mathcal{L}$ の同じ文を満たす場合、つまり $\operatorname{Th}(\mathfrak{A}) = \operatorname{Th}(\mathfrak{B})$ の場合、**基本的に同等**であり、$\mathfrak{A} \equiv \mathfrak{B}$ と書かれます。
:::

::: lean def:lsk-elementary-equivalence
:::

@thm:fol-isomorphism-invariance により、同型構造は要素的に同等です。逆は失敗します。 @prop:lsk-nonstandard-n の構造 $\mathfrak{M}$ は $\operatorname{Th}(\mathfrak{N})$ のモデルなので、$\operatorname{Th}(\mathfrak{N}) \subseteq \operatorname{Th}(\mathfrak{M})$ になります。各文 $\sigma$ では、$\sigma$ と $\neg \sigma$ のいずれかが $\operatorname{Th}(\mathfrak{N})$ 内にあり、$\mathfrak{M}$ は両方を満たしません。つまり、$\operatorname{Th}(\mathfrak{M}) = \operatorname{Th}(\mathfrak{N})$と$\mathfrak{M} \equiv \mathfrak{N}$ですが、$\mathfrak{M} \not\cong \mathfrak{N}$です。同じ議論は、$\operatorname{Th}(\mathfrak{A})$ のモデルが $\mathfrak{A}$ と要素的にまったく同等の構造であることを示しています。

## 基礎基礎構造物

部分構造は、より大きな構造 (@prop:fol-substructure-qf) と同じ式を量化子なしで満たします。量化子を使用すると、これが失敗する可能性があります。 $\mathfrak{A} = (\mathbb{N}, <)$ と $\mathfrak{B} = (\mathbb{Z}, <)$ とします。続いて$\mathfrak{A} \subseteq \mathfrak{B}$。式 $\exists y \, (y < x)$ は、$0$ の $\mathfrak{A}$ では false であり、$0$ の $\mathfrak{B}$ では true であり、証人 $-1$ は $\mathbb{N}$ の外にあります。

::: definition def:lsk-elementary-substructure (基礎基礎構造)
$\mathfrak{A} \subseteq \mathfrak{B}$ にしましょう。次に、$\mathfrak{A}$ は、$\mathfrak{B}$ の **基本部分構造** であり、各式 $\varphi(x_1, \dots, x_n)$ およびすべての $a_1, \dots, a_n \in A$ の場合、$\mathfrak{A} \preccurlyeq \mathfrak{B}$ と書かれます。
$$ \mathfrak{A} \models \varphi[a_1, \dots, a_n] \quad \text{if and only if} \quad \mathfrak{B} \models \varphi[a_1, \dots, a_n] . $$
また、$\mathfrak{B}$ は $\mathfrak{A}$ の *基本的な拡張* であるとも言います。
:::

::: lean def:lsk-elementary-substructure
:::

$n = 0$ のケースは、$\mathfrak{A} \preccurlyeq \mathfrak{B}$ が $\mathfrak{A} \equiv \mathfrak{B}$ を暗黙的に示すことを示しています。逆は失敗します。@exr:lsk-shifted-n は、より大きな構造と同型であるため、基本的に等価な部分構造を与えますが、基本的な部分構造ではありません。この関係はチェーンに沿って適切に動作します。

::: proposition prop:lsk-elementary-chain (基本基礎構造の連鎖)
$\mathfrak{A}$、$\mathfrak{B}$、$\mathfrak{C}$ を $\mathcal{L}$ 構造とします。

1. $\mathfrak{A} \preccurlyeq \mathfrak{B}$ と $\mathfrak{B} \preccurlyeq \mathfrak{C}$ の場合は、$\mathfrak{A} \preccurlyeq \mathfrak{C}$。
2. $\mathfrak{A} \preccurlyeq \mathfrak{C}$、$\mathfrak{B} \preccurlyeq \mathfrak{C}$、$\mathfrak{A} \subseteq \mathfrak{B}$の場合は、$\mathfrak{A} \preccurlyeq \mathfrak{B}$。
:::

::: proof
数式を$\varphi(x_1, \dots, x_n)$、リストを$a_1, \dots, a_n \in A$とし、$\vec{a}$と書きます。 @fig:lsk-elementary-chain は状況を示します。パート 1 では、$\mathfrak{A} \preccurlyeq \mathfrak{B}$ 以降、$\mathfrak{B} \models \varphi[\vec{a}]$ の場合に限り、$\mathfrak{A} \models \varphi[\vec{a}]$ になります。また、$\vec{a}$ は $B$ および $\mathfrak{B} \preccurlyeq \mathfrak{C}$ に含まれるため、これは $\mathfrak{C} \models \varphi[\vec{a}]$ の場合に限り当てはまります。パート 2 では、$\mathfrak{A} \models \varphi[\vec{a}]$ と $\mathfrak{B} \models \varphi[\vec{a}]$ の両方が、$\mathfrak{C} \models \varphi[\vec{a}]$ の場合にのみ成立します。 $\mathfrak{A} \subseteq \mathfrak{B}$も与えられます。
:::

::: figure fig:lsk-elementary-chain {fig=f2-lsk-elementary-chain width=0.9}
ネストされたユニバースとしてのチェーン $\mathfrak{A} \preccurlyeq \mathfrak{B} \preccurlyeq \mathfrak{C}$。値 $a \in A$ を持つ数式 $\varphi(x)$ は、3 つの構造すべてで同じ真理値を持ちます。値 $b \in B \setminus A$ を持つ式は、$\mathfrak{B}$ と $\mathfrak{C}$ で同じ真理値を持ち、$\mathfrak{A}$ は $b$ でそれを評価できません。
:::

## タルスキー・ヴォート・テスト

$\mathfrak{A} \preccurlyeq \mathfrak{B}$の定義は$\mathfrak{A}$の真偽を問うものです。次のテストでは、$\mathfrak{B}$ の真実についてのみ質問します。したがって、$A$ の構造について何も知る前に、$B$ のサブセット $A$ に適用されます。

::: theorem thm:lsk-tarski-vaught (タルスキー・ヴォート試験)
$\mathfrak{A} \subseteq \mathfrak{B}$ にしましょう。次に、各式 $\varphi(x_1, \dots, x_n, y)$ とすべての $a_1, \dots, a_n \in A$ について、その場合のみ $\mathfrak{A} \preccurlyeq \mathfrak{B}$: $\mathfrak{B} \models \exists y \, \varphi[a_1, \dots, a_n]$ の場合、一部の $b \in A$ については $\mathfrak{B} \models \varphi[a_1, \dots, a_n, b]$。
:::

@thm:lsk-tarski-vaught の状態を **タルスキー-ヴォート テスト**と呼びます。 @fig:lsk-tarski-vaught がそれを示しています。

::: proof
$\mathfrak{A} \preccurlyeq \mathfrak{B}$ と $\mathfrak{B} \models \exists y \, \varphi[\vec{a}]$ とします。次に、$\mathfrak{A} \models \exists y \, \varphi[\vec{a}]$、つまり $b \in A$ の場合は $\mathfrak{A} \models \varphi[\vec{a}, b]$、$\mathfrak{A} \preccurlyeq \mathfrak{B}$ 以降は $\mathfrak{B} \models \varphi[\vec{a}, b]$ になります。

逆に、テストを保留します。 $\varphi$ の接続詞と数量詞の数に関する帰納法によって、$A$ のすべての $\vec{a}$ について、$\mathfrak{B} \models \varphi[\vec{a}]$ の場合にのみ $\mathfrak{A} \models \varphi[\vec{a}]$ になることを示します。アトミック $\varphi$ の場合、これは @prop:fol-substructure-qf です。接続詞の場合は、@def:fol-satisfaction の節と帰納法の仮説から導き出されます。 $\varphi$ を $\exists y \, \psi(\vec{x}, y)$ とします。 $\mathfrak{A} \models \varphi[\vec{a}]$ の場合、ある $b \in A$ については $\mathfrak{A} \models \psi[\vec{a}, b]$、つまり帰納法仮説により $\mathfrak{B} \models \psi[\vec{a}, b]$、そして $\mathfrak{B} \models \varphi[\vec{a}]$ となります。 $\mathfrak{B} \models \varphi[\vec{a}]$ の場合、テストでは $b \in A$ と $\mathfrak{B} \models \psi[\vec{a}, b]$ が得られます。帰納法の仮説では $\mathfrak{A} \models \psi[\vec{a}, b]$ なので、$\mathfrak{A} \models \varphi[\vec{a}]$ となります。 $\varphi$ を $\forall y \, \psi(\vec{x}, y)$ とします。その後、$\mathfrak{B} \models \varphi[\vec{a}]$ は $\mathfrak{B} \models \exists y \, \neg \psi[\vec{a}]$ の場合にのみ失敗します。 $\neg \psi$ に適用されたテストによると、これは、一部の $b \in A$ が $\mathfrak{B} \models \neg \psi[\vec{a}, b]$ である場合にのみ当てはまります。帰納法の仮説によれば、これは、ある $b \in A$ に対して $\mathfrak{A} \models \neg \psi[\vec{a}, b]$ の場合に限り、つまり $\mathfrak{A} \models \varphi[\vec{a}]$ が失敗した場合にのみ当てはまります。
:::

::: lean thm:lsk-tarski-vaught
:::

::: figure fig:lsk-tarski-vaught {fig=f2-lsk-tarski-vaught width=0.9}
タルスキー・ヴォートテスト。ユニバース $A$ は $B$ の一部です。 $A$ のパラメータ $\vec{a}$ の場合、式 $\varphi(\vec{a}, y)$ は $B$ (ドット) に証人を持ちます。このテストでは、黒点のように、そのうちの少なくとも 1 つが $A$ にあることを要求します。すべての証人が $A$ の外側にある場合、$\mathbb{N} \subseteq \mathbb{Z}$ の $0$ における式 $\exists y \, (y < x)$ のように、$\mathfrak{A}$ は基本部分構造ではありません。
:::

::: example ex:lsk-q-in-r (実数における合理性)
$\mathfrak{A} = (\mathbb{Q}, <)$ と $\mathfrak{B} = (\mathbb{R}, <)$ とします。 $\mathfrak{A} \preccurlyeq \mathfrak{B}$をテストで示します。 $a_1 < \dots < a_n$ を有理数とし、$\mathfrak{B} \models \varphi[a_1, \dots, a_n, b]$ を実際の $b$ とします。 $b$ が $a_k$ の 1 つである場合、それは $\mathbb{Q}$ にあります。それ以外の場合、$b$ は、$a_1, \dots, a_n$ がラインをカットする開いた区間の 1 つに位置します。同じ間隔で合理的な $q$ を選択してください。 $h \colon \mathbb{R} \to \mathbb{R}$ をこの区間外の恒等とし、区間上では $h$ を $b$ の両側で、$h(b) = q$ と同じ端点を持つ線形とします。最初と最後の間隔では、$h$ は $b$ の無制限側の変換です。この場合、$h$ は増加全単射なので、$\mathfrak{B}$ から $\mathfrak{B}$、および $h(a_k) = a_k$ への同型写像になります。 @thm:fol-isomorphism-invariance、$\mathfrak{B} \models \varphi[a_1, \dots, a_n, q]$による。したがって、証人 $q \in \mathbb{Q}$ によるテストは成立します。
:::

## 基本的な埋め込み

::: definition def:lsk-elementary-embedding (初歩的な埋め込み)
$\mathfrak{A}$ と $\mathfrak{B}$ を $\mathcal{L}$ 構造とします。 $\mathfrak{A}$ の $\mathfrak{B}$ への **基本的な埋め込み** は、各式 $\varphi(x_1, \dots, x_n)$ およびすべての $a_1, \dots, a_n \in A$ に対して、次のような関数 $h \colon A \to B$ です。
$$ \mathfrak{A} \models \varphi[a_1, \dots, a_n] \quad \text{if and only if} \quad \mathfrak{B} \models \varphi[h(a_1), \dots, h(a_n)] . $$
:::

::: lean def:lsk-elementary-embedding
:::

基本的な埋め込みは単射的です。定義を $x_1 = x_2$ に適用します。原子式 $c = x_1$、$f(x_1, \dots, x_n) = x_{n + 1}$、および $R(x_1, \dots, x_n)$ を使用すると、画像 $h[A]$ は $\mathfrak{B}$ の部分構造の宇宙であり、$h$ は $\mathfrak{A}$ からの同型写像であることがわかります。画像は$\mathfrak{B}$の基本下部構造です。逆に、基本部分構造の包含マップは基本埋め込みであり、各同型写像も同様です。したがって、基本的な埋め込みは、基本的な部分構造への同型写像です。ウルトラパワーは基本的な埋め込みを提供します。

::: proposition prop:lsk-diagonal (斜めの埋め込み)
$\mathfrak{B}$ を $\mathcal{L}$ 構造とし、$U$ を $I$ 上の限外フィルターとします。値 $b$ を持つ定数関数のクラスに $b$ を送信するマップ $d \colon B \to B^I / U$ は、$\mathfrak{B}$ の $\mathfrak{B}^I / U$ への基本的な埋め込みです。
:::

::: proof
$\varphi(x_1, \dots, x_n)$ を式、$b_1, \dots, b_n \in B$ とし、$\hat{b}_k$ を値 $b_k$ の定数関数とします。各列 $i$ の構造は $\mathfrak{B}$ で、値は $b_1, \dots, b_n$ です。したがって、$\| \varphi[\hat{b}_1, \dots, \hat{b}_n] \|$ は、$\mathfrak{B} \models \varphi[b_1, \dots, b_n]$ の場合は $I$、そうでない場合は $\emptyset$ になります。 $\mathfrak{B} \models \varphi[b_1, \dots, b_n]$ の場合に限り、@thm:lsk-los、$\mathfrak{B}^I / U \models \varphi[d(b_1), \dots, d(b_n)]$ によります。
:::

::: lean prop:lsk-diagonal
:::

@ex:lsk-ultrapower-n では、$d(n)$ は $\bar{n}$ の値であるため、数値の値は、$\mathfrak{N}$ と同型の $\mathfrak{M}$ の基本部分構造を形成します。同様に、実数フィールド $\mathfrak{R}$ は、無限に小さい要素 $\varepsilon$ を含む @sec:lsk-ultraproducts のウルトラパワーに要素的に埋め込まれます。

::: check chk:lsk-elementary
1. $(\mathbb{N}, <)$ は $(\mathbb{Z}, <)$ と基本的に同等ですか?答えを示す文を教えてください。
2. $\mathfrak{A} \subseteq \mathfrak{B}$ を $\mathfrak{A} \preccurlyeq \mathfrak{B}$ とし、$A$ を有限とします。 $A = B$ を表示します。 $A$ の要素 $a_1, \dots, a_n$ で式 $\exists y \, (\neg y = x_1 \wedge \dots \wedge \neg y = x_n)$ を使用します。
3. @ex:lsk-q-in-r で、$a_1 = 1$ と $a_2 = 2$ の場合、$b = \sqrt{2}$ はどの区間に含まれますか? $h(\sqrt{2}) = \tfrac{3}{2}$ で $h$ の地図を書き留めます。
:::
