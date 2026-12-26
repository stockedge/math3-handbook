---
title: 演習
---

::: exercise exr:lsk-small-claims {level=1}
@thm:lsk-compactness または @cor:lsk-compactness-consequence を使用します。

1. $T$ を理論、$\sigma$ を $T$ の各無限モデルで真となる文とします。少なくとも $n$ 要素を持つ $T$ の各モデルで $\sigma$ が真となるような数値 $n$ が存在することを示します。
2. $\mathcal{L} = \{ < \}$ にしましょう。 $\operatorname{Th}(\mathbb{N}, <)$ には、その下に無限に多くの要素を持つ要素を持つモデルがあることを示します。
3. $T$ に、$P$ が $n \geq 1$ ごとにちょうど $n$ 要素を持つモデルがあるとします。 $T$ には $P$ が無限大となるモデルがあることを示します。
:::

::: exercise exr:lsk-q-substructures {level=1}
$(\mathbb{Q}, <)$ の次の部分構造のうち、基本部分構造はどれですか: $(\mathbb{Z}, <)$;順序を伴う正の有理数。順序を含む区間 $(0, 1)$ の有理数。セット$\{0\}$? Tarski-Vaught テストと @ex:lsk-q-in-r の方法を使用します。
:::

::: exercise exr:lsk-finite-filters {level=1}
$I$ を $n$ 要素を含む有限集合とする。 $\mathcal{P}(I)$ の各適切なフィルターが空ではない集合 $X \subseteq I$ の主フィルター $\{ Y : X \subseteq Y \}$ であることを示します。 $I$ の適切なフィルターとウルトラフィルターを数え、それらを $I = \{0, 1, 2\}$ にリストします。
:::

::: exercise exr:lsk-finite-ultrapower {level=1}
$\mathfrak{A}$ を有限構造とし、$U$ を集合 $I$ 上の限外フィルターとします。 @prop:lsk-diagonal の対角埋め込みが $A$ から $A^I / U$ への全単射であることを示します。つまり$\mathfrak{A}^I / U \cong \mathfrak{A}$。ヒント: 関数 $a \colon I \to A$ は有限の多くの値を取ります。
:::

::: exercise exr:lsk-finite-variants {level=2}
$\mathcal{L}$ を言語とします。

1. 偶数の要素を持つ有限構造を正確にモデルとして持つ文のセットはないことを示してください。
2. 無限の構造は $\{ \lambda_n : n \geq 1 \}$ のモデルであるが、有限の文セットのモデルではないことを示します。
:::

::: exercise exr:lsk-char-zero {level=2}
モデルがまさに特性 $0$ のフィールドである $\mathcal{L}_{\mathrm{ring}}$ の文の有限集合が存在しないことを示します。ヒント: 有限集合は 1 つの文に置き換えることができ、それに @prop:lsk-char-p が適用されます。
:::

::: exercise exr:lsk-shifted-n {level=2}
$\mathfrak{B} = (\mathbb{N}, <)$ と $\mathfrak{A}$ を $\mathbb{N} \setminus \{0\}$ 上のそのサブ構造とします。 $n \mapsto n - 1$ が $\mathfrak{A}$ から $\mathfrak{B}$ への同型写像であるため、$\mathfrak{A} \equiv \mathfrak{B}$ であることを示します。次に、$\mathfrak{A} \models \varphi[a]$ と $\mathfrak{B} \models \varphi[a]$ が失敗するような式 $\varphi(x)$ と要素 $a \in A$ を与えます。 Tarski-Vaught テストで見逃される証人は誰ですか?
:::

::: exercise exr:lsk-char-p-converse {level=2}
$\sigma$ を、無限に多くの素数 $p$ に対して特性 $p$ の各フィールドで真となる $\mathcal{L}_{\mathrm{ring}}$ の文とする。特性 $0$ のあるフィールドで $\sigma$ が真であることを @prop:lsk-char-p で示します。特性 $0$ の各フィールドで $\sigma$ が true である必要がないことを示す例を示します。
:::

::: exercise exr:lsk-compute {level=2 compute=true}
たとえば、examples/F2/fol の `Structure` と `True` を使用して、$\mathbb{F}_p$ 内の言語 $\{0, 1, +, \cdot\}$ の文を評価するプログラムを作成します。各素数 $p < 200$ について、次のように評価します。 $\exists x \, (x \cdot x = 1 + 1)$; $\exists x \, (x \cdot x + 1 = 0)$; $\exists x \, (x \cdot x + 1 + 1 = 0)$;最後の 3 つの論理和。 $\exists x \, \exists y \, (x \cdot x + y \cdot y + 1 = 0)$; $\forall x \, (x \cdot x \cdot x = x)$; $\forall x \, \exists y \, (y \cdot y \cdot y = x)$; $\forall x \, (\neg (x = 0) \to \exists y \, (x \cdot y = 1))$。データ内のすべての大きな $p$ に当てはまる文はどれですか? $\mathbb{Q}$ に当てはまるのはどれですか? @prop:lsk-char-p と @exr:lsk-char-p-converse を比較し、最後の 2 つの文が失敗する素数のパターンを見つけます。
:::

::: exercise exr:lsk-ultrapower-order {level=2}
$\mathfrak{M} = \mathfrak{N}^{\mathbb{N}} / U$ を @ex:lsk-ultrapower-n と同様にして、$d = [(0, 1, 2, 3, \dots)]$ と $e = [(0, 2, 4, 6, \dots)]$ とします。 $\mathfrak{M}$ の $d + d = e$ と $d < e$ を表示します。 $\forall x \, \exists y \, (y + y = x \vee S(y + y) = x)$ という文は $\mathfrak{N}$ で true になります。偶数のセットが $U$ にある場合、$d$ は $\mathfrak{M}$ 内で偶数であり、それ以外の場合は奇数であることを示します。
:::

::: exercise exr:lsk-los-forall {level=3}
@thm:lsk-los の証明を完了します。$\varphi = (\psi \to \chi)$、$\varphi = (\psi \leftrightarrow \chi)$、$\varphi = \forall y \, \psi$ の場合を証明します。 @sec:lsk-ultraproducts のリストにある限外フィルターのプロパティを使用します。各ケースでどのプロパティが使用されますか?また、限外フィルターではないフィルターではどのケースが失敗しますか?
:::

::: exercise exr:lsk-automorphisms {level=3}
$\mathfrak{A} \subseteq \mathfrak{B}$ にしましょう。各有限集合 $F \subseteq A$ および各 $b \in B$ に対して、$a \in F$ および $h(b) \in A$ ごとに、$\mathfrak{B}$ から $\mathfrak{B}$ への同型 $h$ と $h(a) = a$ があるとします。 $\mathfrak{A} \preccurlyeq \mathfrak{B}$ を表示します。 @ex:lsk-q-in-r と @exr:lsk-q-substructures がこれをどのように使用するかを説明します。
:::

::: exercise exr:lsk-elementary-union {level=3}
$\mathfrak{A}_0 \preccurlyeq \mathfrak{A}_1 \preccurlyeq \mathfrak{A}_2 \preccurlyeq \dots$ を $\mathcal{L}$ 構造のチェーンとし、$\mathfrak{A}$ を $A_k$ 上の各 $\mathfrak{A}_k$ と一致する $A = \bigcup_k A_k$ 上の構造とします。各 $k$ の $\mathfrak{A}_k \preccurlyeq \mathfrak{A}$ を表示します。 $\varphi$ の帰納法により、$A_k$ の $\vec{a}$ について、$\mathfrak{A} \models \varphi[\vec{a}]$ の場合に限り、$\mathfrak{A}_k \models \varphi[\vec{a}]$ となることを証明してください。
:::

::: exercise exr:lsk-finite-below {level=3}
$\mathcal{L} = \{ < \}$ にしましょう。各要素の下に有限個の要素が存在する線形順序をモデルとする文のセットが存在しないことを示します。 @prop:lsk-well-order-not-axiomatizable と比較してください: 2 つのクラスのどちらに他のクラスが含まれていますか?
:::

::: exercise exr:lsk-connected {level=3}
二項関係記号を$\mathcal{L} = \{ E \}$とします。グラフは、$E$ が対称かつ無反射であり、各 2 つの頂点が $E$ に沿った有限の経路で結ばれるときに接続されるという文のモデルです。 $\mathcal{L}$ の文の集合がモデルとして接続されたグラフを持たないことを示します。定数 $c$ と $d$ を追加し、それぞれの $n$ に、$c$ から $d$ までの長さ $n$ のパスが存在しないことを示す文 $\delta_n$ を追加します。有限サブセットには多くの頂点のパスを使用します。
:::

::: exercise exr:lsk-los {level=4 source=los1955}
[@los1955] のウルトラ積に関する定理の説明を読んでください。 @def:lsk-ultraproductの表記で書き、その仮説を@thm:lsk-losと比較してみます。次に、ウルトラパワーの定理の次の形式を証明します。各式 $\varphi(x_1, \dots, x_n)$ および $a_1, \dots, a_n \in B^I$ では、$\mathfrak{B}^I / U \models \varphi[[a_1], \dots, [a_n]]$ の場合に限り、セット $\| \varphi[a_1, \dots, a_n] \|$ は $U$ に含まれます。接続詞 $\neg$ と $\wedge$ および量化子 $\exists$ のみを使用して帰納法によって証明します。
:::

::: exercise exr:lsk-skolem {level=4 source=skolem1934}
[@skolem1934] では、算術の真の文を満たし、$\mathfrak{N}$ と同型ではない構造が、ウルトラフィルターを使用せずに、$\mathbb{N}$ の関数から構築されます。限外フィルターを置き換えるステップを証明します。 $S_0, S_1, S_2, \dots$ を $\mathbb{N}$ のサブセットのリストとする。各 $k$ について、$J \cap S_k$ が有限になるか、$J \setminus S_k$ が有限になるように、無限集合 $J \subseteq \mathbb{N}$ を構築します。ヒント: 無限セット $J_0 \supseteq J_1 \supseteq \dots$ と $J_{k + 1} \subseteq S_k$ または $J_{k + 1} \cap S_k = \emptyset$ を選択し、それぞれから 1 つの要素を取り出します。次に、関数の可算セット内の $\| \varphi[f_1, \dots, f_n] \|$ と $f_i$ の可算数のセットに対して、そのような $J$ が @thm:lsk-los の $U$ の役割を果たすことができる理由を説明してください。
:::

::: exercise exr:lsk-lowenheim {level=4 source=lowenheim1915}
相対積分に書かれている [@lowenheim1915] の主定理の記述を読んでください。この章の文言で次の場合を証明してください。 $\mathcal{L}$ には関係記号のみを含め、$\sigma = \forall x \, \exists y \, \varphi(x, y)$ には $\varphi$ 量化子を含まないものとします。 $\mathfrak{B}$ を $\sigma$、$b_0 \in B$、$g \colon B \to B$ のモデルとし、それぞれの $b$ に対する $\mathfrak{B} \models \varphi[b, g(b)]$ を持つ関数とします。 $\{ b_0, g(b_0), g(g(b_0)), \dots \}$ の部分構造が $\sigma$ の可算モデルであることを示します。 $\forall x \, \forall y \, \exists z \, \varphi$ という形式のどの文を同じように扱うことができますか?
:::
