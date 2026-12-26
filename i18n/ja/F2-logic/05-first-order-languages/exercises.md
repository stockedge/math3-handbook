---
title: 演習
---

::: exercise exr:fol-terms-formulas {level=1}
$\mathcal{L}_{\mathrm{ar}}$ 言語では、文字列ごとに、それが用語であるか、数式であるか、あるいはそのどちらでもないかを決定します。各項と各式は通常の表記法で書きます。

1. $+ S x \cdot y 0$
2. $S + x$
3. ${<} S 0 + x y$
4. $\forall x = x$
5. $\exists x \, ({<} x y \to \forall y = x y)$
6. $\forall 0 \, {<} 0 0$
7. $\neg = \cdot x x S 0$
:::

::: exercise exr:fol-free-variables {level=1}
言語 $\{c, f, R\}$ で、各式の $\operatorname{FV}(\varphi)$ を見つけて、どの式が文であるかを言います。

1. $\forall x \, (R(x, y) \to \exists y \, R(y, x))$
2. $\exists x \, R(x, x) \wedge R(x, c)$
3. $\forall x \, \forall y \, (R(x, y) \to R(f(y), f(x)))$
4. $\exists z \, (f(z) = x) \to \forall x \, (f(z) = x)$

次に、$x$ にも境界オカレンスがある $\operatorname{FV}(\varphi) = \{x\}$ を含む式 $\varphi$ を与えます。
:::

::: exercise exr:fol-evaluate-four {level=1}
@fig:fol-structure-tables の構造 $\mathfrak{A}$ の各文を決定し、証人または反例を示します。

1. $f(c) = f(f(f(f(c))))$
2. $\forall x \, \exists y \, (R(x, y) \wedge \neg (y = x))$
3. $\forall x \, \forall y \, \forall z \, ((R(x, y) \wedge R(y, z)) \to R(x, z))$
4. $\exists x \, R(x, c)$

@fig:fol-digraph-structureのグラフ$\mathfrak{G}$の各文章を決めます。

5. $\forall x \, \forall y \, \forall z \, ((E(x, y) \wedge E(y, z)) \to E(z, x))$
6. $\exists x \, \exists y \, (E(x, y) \wedge E(y, x))$
7. $\forall x \, (\exists y \, E(y, x) \to \exists y \, E(x, y))$
:::

::: exercise exr:fol-evaluate-z5 {level=1}
$\{0, 1, +, \cdot\}$という言語の各文を$\mathbb{Z}_5$と$\mathbb{Z}_6$で決定します。

1. $\forall x \, \exists y \, (x + y = 0)$
2. $\forall x \, (\neg (x = 0) \to \exists y \, (x \cdot y = 1))$
3. $\forall x \, \forall y \, (x \cdot y = 0 \to (x = 0 \vee y = 0))$
4. $\exists x \, (x \cdot x = 1 + 1 + 1 + 1)$
5. $\forall x \, (x + x + x + x + x = 0)$
6. $\forall x \, \exists y \, (y \cdot y = x)$
:::

::: exercise exr:fol-count-structures {level=1}
1. 言語 $\{c, f, R\}$ の構造体にはユニバース $\{0, 1\}$ がいくつありますか?
2. 1 つの定数シンボルと 1 つのバイナリ関数シンボルを持つ言語で、事前に固定された $n$ 要素を持つユニバースを持つ構造はいくつありますか? $n = 2$ の数値を計算します。
3. 宇宙 $\{0, 1, 2\}$ の $\{E\}$ の構造は、$\forall x \, \forall y \, (E(x, y) \to E(y, x))$ のモデルとしていくつありますか?
:::

::: exercise exr:fol-write-sentences {level=2}
プロパティごとに文章を書きます。

1. 空の言語で言えば、宇宙には正確に 3 つの要素があります。
2. $\{<\}$ 言語では、$<$ は最小要素を持ち、最大要素を持たない厳密な合計順序です。
3. $\{0, 1, +, \cdot\}$ 言語では、各要素は平方根を持ちます。 $0$ 以外の各要素にはちょうど 2 つの平方根があります。
4. $\{E\}$ 言語では、いくつかの頂点には 1 つの外向きエッジがあります。
5. $\{c, f, R\}$ 言語では、$f$ は全単射です。

パート 3 の文のうち、$\mathbb{Z}_5$ で正しいものはどれですか?
:::

::: exercise exr:fol-coincidence-terms {level=2}
1. $s_1$ と $s_2$ が $\operatorname{var}(t)$ について同意するようにします。 $t$ の帰納法により、$t^{\mathfrak{A}}[s_1] = t^{\mathfrak{A}}[s_2]$ を証明します。
2. 構造、式 $\varphi$、および $\operatorname{FV}(\varphi)$ の 1 つの変数を除く各変数で一致する 2 つの代入を指定します。たとえば、1 つの代入は $\varphi$ を満たし、もう 1 つは満たさないものとします。
3. 文章の $\mathfrak{A} \models \sigma$ の定義で @thm:fol-coincidence が使用されている場所を説明します。
:::

::: exercise exr:fol-countermodel {level=2}
それぞれの公式に対抗モデルを与えます。

1. $\forall x \, (R(x) \vee S(x)) \to (\forall x \, R(x) \vee \forall x \, S(x))$
2. $(\exists x \, R(x) \wedge \exists x \, S(x)) \to \exists x \, (R(x) \wedge S(x))$
3. $\forall x \, \exists y \, R(x, y) \to \exists x \, R(x, x)$
4. $(\forall x \, \exists y \, R(x, y) \wedge \forall x \, \forall y \, \forall z \, ((R(x, y) \wedge R(y, z)) \to R(x, z))) \to \exists x \, R(x, x)$

次に、パート 4 の公式が各有限構造において真であることを示します。
:::

::: exercise exr:fol-z-q-addition {level=2}
1. $(\mathbb{Q}, 0, +)$ では true、$(\mathbb{Z}, 0, +)$ では false となる、$\{0, +\}$ 言語の文を与えてください。 2 つの構造は同型ではないと結論付けます。
2. $(\mathbb{Z}_5, 0, +)$ では true、$(\mathbb{Z}, 0, +)$ では false となる $\{0, +\}$ の文を与えてください。
3. $2\mathbb{Z}$ を偶数の整数のセットとする。 $(\mathbb{Z}, 0, +)$ と $(2\mathbb{Z}, 0, +)$ が同じ文を満たすことを示します。
:::

::: exercise exr:fol-valid-or-not {level=2}
各式が有効かどうかを判断します。証拠または反証を示してください。

1. $\exists x \, (R(x) \wedge S(x)) \to (\exists x \, R(x) \wedge \exists x \, S(x))$
2. $\forall x \, (R(x) \to S(x)) \to (\exists x \, R(x) \to \exists x \, S(x))$
3. $(\forall x \, R(x) \to \forall x \, S(x)) \to \forall x \, (R(x) \to S(x))$
4. $\neg \exists y \, \forall x \, (R(x, y) \leftrightarrow \neg R(x, x))$
5. $\forall x \, (x = c) \to \forall x \, \forall y \, (x = y)$
6. $\exists x \, \exists y \, \neg (x = y)$
:::

::: exercise exr:fol-count-models {level=2 compute=true}
Examples/F2/fol の関数 `CountModels` または独自のプログラムを使用して、次のユニバース $\{0, 1, \dots, n - 1\}$ ($n = 1, 2, 3, 4$ の場合) を持つモデルをカウントします。

1. 言語 $\{<\}$ の半順序の公理 ($<$ は $\leq$ と読みます): 再帰性、非対称性、推移性。
2. 同値関係の公理。

第 6 章の F1 による等価関係の数値を説明してください。プログラムの $n = 4$ にはどれくらいの時間がかかりますか?また、なぜ $n = 5$ の方がはるかに長い時間がかかるのでしょうか?
:::

::: exercise exr:fol-simultaneous-substitution {level=3}
個別の変数 $x_1, \dots, x_n$ に対する *同時置換* $\varphi[t_1/x_1, \dots, t_n/x_n]$ は、各 $x_i$ の自由な出現を 1 ステップで $t_i$ に置き換えます。

1. @def:fol-term-substitution のように、項と式の再帰によって定義します。
2. $(R(x, y)[y/x])[x/y] = R(x, x)$ ながら $R(x, y)[y/x, x/y] = R(y, x)$ を表示します。したがって、同時置換は、一度に 1 つの変数を実行する置換ではありません。
3. 同時置換の「置換可能」を定義し、各 $t_i$ が $\varphi$ の $x_i$ に置換可能である場合、$\mathfrak{A} \models \varphi[s']$ の場合に限り $\mathfrak{A} \models \varphi[t_1/x_1, \dots, t_n/x_n][s]$ を置換可能です。ここで、各 $i$ については $s'(x_i) = t_i^{\mathfrak{A}}[s]$ が、他の変数 $y$ については $s'(y) = s(y)$ となります。
:::

::: exercise exr:fol-homomorphism-positive {level=3}
$h \colon A \to B$ を、@def:fol-isomorphism の条項 1 と 2 を満たし、条項 3 の 1 つの方向のみを満たす全単射関数とします: $(a_1, \dots, a_n) \in R^{\mathfrak{A}}$ の場合は $(h(a_1), \dots, h(a_n)) \in R^{\mathfrak{B}}$。

1. $\varphi$ は、$\wedge$、$\vee$、$\forall$、$\exists$ のみを使用した $\bot$ 以外の原子式から構築されます。 $\mathfrak{A} \models \varphi[s]$ が $\mathfrak{B} \models \varphi[h \circ s]$ を暗黙的に示すことを証明します。
2. このような $h$ の例と、$\mathfrak{A}$ では true、$\mathfrak{B}$ では false となる $\neg$ を含む式を示します。
3. パート 1 の証明では、$h$ が全射であることがどこで使用されていますか? $h$が単射であることを利用しているのでしょうか？
:::

::: exercise exr:fol-prenex-forms {level=3}
1. $(\forall x \, R(x) \wedge \exists x \, S(x)) \to \exists x \, (R(x) \wedge S(x))$ の prenex 形式を検索します。
2. $\neg \forall x \, (R(x) \to \exists y \, S(x, y))$ の prenex 形式を検索します。
3. $\exists x \, R(x) \leftrightarrow \exists y \, S(y)$ の接頭辞形式を見つけて、その中の量化子を数えます。
4. $\forall x \, R(x) \vee \forall x \, S(x)$ が $\forall x \, (R(x) \vee S(x))$ と論理的に等価ではないことを対抗モデルで示します。 @thm:fol-prenex の証明のどのステップでこの間違いを防ぐことができますか?
:::

::: exercise exr:fol-relations-three {level=3}
$\{0, 1, 2\}$ の順列 $\pi$ は、関係 $E$ を $\{0, 1, 2\}$ から $\pi(E) = \{(\pi(a), \pi(b)) : (a, b) \in E\}$ にマップし、いくつかの $\pi$ が一方を他方にマップする場合、2 つの関係は $\{E\}$ に同型構造を与えます。

1. $E$ と $\pi(E) = E$ の関係がペアのセット上の $\pi$ の軌道の和集合であることを示し、6 つの順列のそれぞれについて $\pi(E) = E$ との関係を数えます。
2. クラス数はこれら 6 つの数値の平均であるというバーンサイドの計数補題を使用して、$104$ 同型クラスが存在することを示します。
3. $\{0, 1\}$ についても同様にして、クラスのリストから答え $10$ を確認します。
:::

::: exercise exr:fol-universal-substructure {level=3}
*普遍的* 文は、数量詞のない $\theta$ を含む文 $\forall x_1 \cdots \forall x_n \, \theta$ であり、*存在的* 文は $\exists x_1 \cdots \exists x_n \, \theta$ です。

1. 証明: $\mathfrak{A} \subseteq \mathfrak{B}$ と普遍文が $\mathfrak{B}$ で真である場合、それは $\mathfrak{A}$ でも真です。
2. 証明: $\mathfrak{A} \subseteq \mathfrak{B}$ と存在文が $\mathfrak{A}$ で真である場合、それは $\mathfrak{B}$ でも真です。
3. 厳密な合計注文の空でない各サブセットと、そこに切り詰められた注文が厳密な合計注文であると結論付けます。
4. 密度文 $\delta$ が論理的にどの汎用文とも等価ではないことを示します。
:::

::: exercise exr:fol-tarski-sequences {level=4 source=tarski1971}
この演習では、代入の代わりにシーケンスに対する満足度の定義を記述します。出典の論文にある満足の定義を読み、@def:fol-satisfactionと比較してください。 $\mathfrak{A}$ を構造体、*シーケンス* を関数 $\mathbb{N} \to A$ とすると、シーケンス $(a_0, a_1, a_2, \dots)$ は $a_i$ を変数 $v_i$ に割り当てます。

1. $s \mapsto (s(v_0), s(v_1), \dots)$ が代入からシーケンスへの全単射であることを示します。
2. シーケンスについては、@def:fol-satisfaction の条項 6 と 7 を記述します。シーケンスは、最大でも $i$ の位置でそれと異なる各シーケンスが $\varphi$ を満たす場合に、シーケンスは $\forall v_i \, \varphi$ を満たします。
3. 文がすべてのシーケンスによって満たされるか、またはどれにも満たされないことを示します。
4. 文のみの再帰によって真理を定義できない理由を説明してください。文ではない式の真理が必要となるのはどの節ですか?
:::

::: exercise exr:fol-many-sorted {level=4 source=enderton2001}
*多ソート* 言語には、ソートのセット、各ソートの変数、および引数と値にソートが指定されているシンボルがあります。構造体には、ソート $i$ ごとに空ではないユニバース $A_i$ があり、ソート $i$ の変数の量化子は $A_i$ の範囲にあります。たとえば、フィールド上のベクトル空間は、スカラーとベクトルの 2 種類の構造体です。

1. 各ソート $i$ に対する新しい単項関係記号 $S_i$ によって、多数のソートが行われた言語 $\mathcal{L}$ を 1 つのソートを持つ言語 $\mathcal{L}^*$ に変換します。 $i$ の $x$ の $\forall x \, \psi$ を $\forall x \, (S_i(x) \to \psi^*)$ に、$\exists x \, \psi$ を $\exists x \, (S_i(x) \wedge \psi^*)$ に置き換えることにより、$\mathcal{L}$ の各式 $\varphi$ を $\mathcal{L}^*$ の式 $\varphi^*$ に変換します。
2. $A_i$ が素であると仮定して、ユニバースとして $A_i$ を結合した、多数ソートされた構造 $\mathfrak{A}$ を $\mathcal{L}^*$ 構造 $\mathfrak{A}^*$ に変換します。種類外の関数シンボルを解釈する方法を教えてください。
3. $\mathcal{L}$ の各文 $\sigma$ について、$\mathfrak{A}^* \models \sigma^*$ の場合に限り、$\mathfrak{A} \models \sigma$ であることを証明します。
4. パート 2 での選択に至るまで、モデルがまさに $\mathfrak{A}^*$ 構造である $\mathcal{L}^*$ の一連の文を書きます。
:::
