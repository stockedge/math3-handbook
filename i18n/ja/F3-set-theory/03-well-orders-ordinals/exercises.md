---
title: 演習
---

::: exercise exr:wo-which-orders {level=1}
これらのうちどれが順当ですか?そうでないものごとに、最小要素を持たない空でないサブセットを指定します。

1. いつもの注文で$\{n^2 : n \in \mathbb{N}\}$をセット。
2. 通常の $\mathbb{Q}$ の順序で $\{-\tfrac{1}{n} : n \ge 1\}$ を設定します。
3. セット $\mathbb{N}$ は、通常の順序で偶数が最初に来て、次に通常の順序で奇数が来るように順序付けされています。
4. $m + n < m' + n'$、または$m + n = m' + n'$と$m < m'$の場合は、$\mathbb{N} \times \mathbb{N}$と$(m, n) < (m', n')$を設定します。
5. セット $\mathbb{Z}$、$0, -1, 1, -2, 2, -3, 3, \dots$ として注文
6. 辞書順に並んだ文字 a と b の有限文字列のセット。文字列は、その文字列で始まるそれぞれの長い文字列の前に来ます。
:::

::: exercise exr:wo-finite-types {level=1}
1. 各有限井戸次数の次数タイプを指定します: 通常の次数の $\{3, 7, 11\}$。 $\{1, 2\}$ のサブセットのセットをサイズ順に並べ、次に辞書順に並べます。空の注文。
2. オーダー $1 < 2 < 3 < \dots < 0$ の $\mathbb{N}$ のタイプが $\omega + 1$ であることを示します。 $\omega + 1 = \omega \cup \{\omega\}$と同型写像を与える。
3. 2 つのセットは同じですが、パート 2 の順序が通常の順序の $\mathbb{N}$ と同型ではないことを示します。
:::

::: exercise exr:wo-successor-limit {level=1}
それぞれの順序数について、それが $0$、後継、または制限であるかどうかを示します。後続の $\beta + 1$ ごとに、$\beta$ を与えます。

1. $5$
2. $\omega$
3. $\omega + 1$
4. $\omega \cdot 2$、$\{0, 1\} \times \mathbb{N}$ のタイプ
5. すべての後にもう 1 つのポイントがある $\{0, 1\} \times \mathbb{N}$ のタイプ
6. $\omega^2$、辞書編集順の $\mathbb{N} \times \mathbb{N}$ のタイプ
7. $\sup \{2, 4, 6\}$ および $\sup \{2n : n \in \omega\}$
:::

::: exercise exr:wo-segments-small {level=1}
1. $\omega + 1$ の最初のセグメントをリストします。どれが適切で、$(\omega + 1)_a$ の形式のものはどれですか?
2. $\{0, 1\} \times \mathbb{N}$ では、集合 $\{0\} \times \mathbb{N}$ が初期線分であることを示し、点以下の線分として記述します。
3. 線形次数の初期セグメントの和集合が初期セグメントであり、交差も同様であることを示します。
:::

::: exercise exr:wo-increasing {level=2}
@lem:wo-increasing を 2 番目の方法で証明します。 $f : W \to W$ が増加し、一部の $x$ については $f(x) < x$ が増加しているとします。 $x > f(x) > f(f(x)) > \dots$ を表示すると、@prop:wo-basic-facts のパート 4 から矛盾が生じます。次に、最小要素の順序である $[0, 1]$ の有理数では補題が失敗することを例で示します。
:::

::: exercise exr:wo-iso-unique {level=2}
@lem:wo-increasing を使用せずに @prop:wo-iso-unique を証明します。 $f, g : A \to B$ を同型とし、それらが異なると仮定します。 $a$ を $A$ と $f(a) \ne g(a)$ の最小要素とし、$f(a) < g(a)$ とします。 $f(a)$ が $g$ のイメージにないことを示して終了します。
:::

::: exercise exr:wo-lex-not-iso {level=2}
$2 = \{0, 1\}$を$0 < 1$にしましょう。 $\omega \times 2$ と $2 \times \omega$ の辞書編集順を考えてみましょう。

1. $\omega \times 2$ が $\omega$ と同型であることを示し、同型を与えます。
2. $2 \times \omega$ が $\omega$ と同型ではないことを示します。
3. @fig:wo-opening のように、両方の注文を点の行として描画します。
:::

::: exercise exr:wo-transitive-ordinals {level=2}
1. これらのセットのうち、順順序数の推移的なセット、つまり @prop:wo-sup による順順序数: $\{0, 1, 2, \omega\}$、$\omega \cup \{\omega, \omega + 1\}$、$\{\alpha \in \omega + 1 : \alpha \ne 3\}$ はどれですか?
2. $\alpha \cap \beta$ が順序数 $\alpha$ および $\beta$ に対する順序数であり、$\alpha \cup \beta$ も順序数の 1 であることを示します。
3. 順順序数ではない推移的なセットを与えてください。
:::

::: exercise exr:wo-descending {level=2}
$(L, <)$ を無限降順シーケンスのない線形順序とします。 $x_0 > x_1 > x_2 > \dots$ $L$ が適切な順序であることを示します。この選択形式を使用します。$S \subseteq L$ が空でなく、$S$ の各要素の下に $S$ の要素がある場合、各 $x \in S$ に $g(x) < x$ を含む関数 $g : S \to S$ が存在します。第 7 章では、この原則である依存的選択について述べ、それが選択の公理からどのように導かれるかを示します。
:::

::: exercise exr:wo-compute-type {level=2 compute=true}
`examples/F3/wellorder` パッケージまたは独自のプログラムを使用します。

1. $(3x \bmod 5) < (3y \bmod 5)$ のときに $x \mathrel{R} y$ となる $\{0, 1, 2, 3, 4\}$ のリレーションに対して @alg:wo-check を実行します。返されるリストと各セグメントの順序タイプを指定します。
2. $(4, 0)$ ペアを追加して、パート 1 のリレーションを失敗させます。アルゴリズムのどのラウンドで最小要素が見つかりませんか?
3. @alg:wo-compare を使用して、パート 1 の順序と $\{0, 1, 2\}$ の順序 $2 < 0 < 1$ を比較してください。どのケースが当てはまり、何が一致するのでしょうか?
:::

::: exercise exr:wo-comparison {level=3}
この演習では、順序数を使用して @thm:wo-comparison の 2 番目の証明を行います。

1. @prop:wo-ordinal-trichotomy を直接証明してください。 $\gamma = \alpha \cap \beta$ が順序数であることを示します。 $\gamma \ne \alpha$ の場合、$\gamma$ が $\alpha \setminus \gamma$ の最小要素であること、つまり $\gamma \in \alpha$ であることを示します。 $\gamma = \alpha$ または $\gamma = \beta$、それ以外の場合は $\gamma \in \alpha \cap \beta = \gamma$ と結論付けます。
2. @prop:wo-ordinal-elements、@prop:wo-sup、および @thm:wo-ordinal-type の証明で、@prop:wo-ordinal-trichotomy を介してのみ @thm:wo-comparison が使用されていることを確認します。
3. @thm:wo-ordinal-type とパート 1 から @thm:wo-comparison を推定します。
:::

::: exercise exr:wo-embed-in-q {level=3}
2 つの要素の間に 3 番目の要素がある場合、線形順序は *密* であり、最小要素と最大要素がない場合は *端点がありません*。 $A$ と $B$ を、端点のない空でない可算高密度線形次数とする。 $A \cong B$ を証明してください。 $A$ を $a_0, a_1, \dots$ として、$B$ を $b_0, b_1, \dots$ としてリストし、@thm:wo-countable-in-q の証明のように段階的に同型写像を構築します。偶数ステップでは、まだ $B$ のパートナーと一致していない最初の $a_i$ を与えます。奇数ステップでは、最初の $b_j$ がまだ $A$ のパートナーと一致していません。 $\mathbb{Q} \cong \mathbb{Q} \cap (0, 1)$ と結論付けます。
:::

::: exercise exr:wo-bounded {level=3}
1. $S$ を順序数のセットとする。 $S$ にない最小順順序数があることを示します。
2. $\beta < \alpha \in S$ が $\beta \in S$ を与えるという意味で、下向きに閉じられた順順序数の集合 $S$ が順順序数であることを示します。
3. すべての極限順順序数のクラスが集合ではないことを示します。ヒント: 各順序数 $\alpha$ について、$\alpha + 1$ の後に $\mathbb{N}$ のコピーが続く順序には、@thm:wo-ordinal-type による順序タイプがあります。この型が $\alpha$ を超える制限順序数であることを示します。
4. すべての後続順序数のクラスが集合ではないことを示します。
:::

::: exercise exr:wo-real-countable {level=3}
$W \subseteq \mathbb{R}$ が $\mathbb{R}$ の通常の順序に従って適切に順序付けされているとします。最大の要素ではない各 $x \in W$ について、$x'$ を $W$ (@prop:wo-basic-facts) の直接の後継者とします。選択肢のないルールに従って、$x < q_x < x'$ を持つ合理的な $q_x$ を選択します。 $x \mapsto q_x$ が単射であることを示し、$W$ が可算であると結論付けます。 $\omega_1$ は $\mathbb{R}$ のサブセットのタイプではないと推測します。
:::

::: exercise exr:wo-order-preserving-type {level=3}
$A$ と $B$ が適切に順序付けされており、$f : A \to B$ が増加しているとします。ただし、必ずしも最初のセグメントに従う必要はありません。 $\operatorname{type}(A) \le \operatorname{type}(B)$ を表示します。ヒント: そうでない場合は、$a$ に対して $B \cong A_a$ を実行すると、$A$ から $A_a$ への増加マップが得られます。順序数 $\alpha$ の各サブセットの順序タイプは最大 $\alpha$ であると結論付けます。
:::

::: exercise exr:wo-burali-forti-paper {level=4 source=buraliforti1897}
van Heijenoort のソースブック [@vanheijenoort1967] の英語翻訳で、1897 年の Burali-Forti の論文をその序文とともに読んでください。 Burali-Forti が完全に秩序のあるクラスと呼んだ順序は何ですか?また、それはカントールの秩序のあるクラスとどのように異なりますか?彼は自分の議論から何を結論づけましたか?彼の結論を @thm:wo-burali-forti と比較し、ムーアとガルシアディエゴの論文 [@moore1981] を使用して、この議論がどのようにしてパラドックスとして知られるようになったのかを説明します。
:::

::: exercise exr:wo-von-neumann-paper {level=4 source=vonneumann1923}
超限数に関するフォン ノイマンの 1923 年の論文をドイツ語またはファン ハイエノールトの原典 [@vanheijenoort1967] の英語翻訳で読んでください。順序数の定義を述べ、それを @def:wo-ordinal および @prop:wo-ordinal-elements のパート 1 と比較します。この章の定理は、それぞれの整然とした集合には順順序数があることを示していますが、その証明に置換公理が必要なのはなぜですか?
:::
