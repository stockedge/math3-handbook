---
title: 通常の限外フィルター
---

Fodor の補題 (@thm:club-fodor) は、定常集合では回帰関数が一定であることを示しています。可測基数に対する優れた限外フィルターでは、さらに多くのことが当てはまります。そのような関数は *大きな* 集合では定数です。このセクションでは、そのような限外フィルターを見つけて、それを分配定理に使用します。

## ID の下位の関数

::: definition def:msbl-normal (通常の限外濾過器)
$\kappa$ を不可算基数とします。 $\kappa$ 上の **通常のウルトラフィルター** は、次のプロパティを持つ $\kappa$ 上の非プリンシパル $\kappa$ 完全ウルトラフィルター $U$ です: $f : \kappa \to \kappa$ と $\{\alpha < \kappa : f(\alpha) < \alpha\} \in U$ の場合、$\{\alpha < \kappa : f(\alpha) = \gamma\} \in U$ を持つ $\gamma < \kappa$ があります。
:::

したがって、「非プリンシパル」と「$\kappa$-complete」は定義の一部です。 $f$ が @def:club-regressive という意味で回帰的である場合、すべての $\alpha > 0$ に対して $f(\alpha) < \alpha$ となり、これは大きなセットになります。 @fig:msbl-normal は、定義で求められるものを示します。 $f$ のグラフは対角線より下にあり、大きなセットでは水平線になります。

::: figure fig:msbl-normal {fig=f9-msbl-normal width=0.6}
ID の下の関数 $f$。通常の限外フィルターの場合、大規模なセットでは 1 つの値 $\gamma$ を取ります。軸上の太いマークがこのセットのポイントです。
:::

関数の代わりにセットを使用した同等の形式もあります。セット $X_\alpha \subseteq \kappa$ の [[対角交差]] を思い出してください。これは、各 $\alpha < \xi$ の $\xi \in X_\alpha$ など、すべての $\xi < \kappa$ のセットです。

::: proposition prop:msbl-diagonal (正規性と斜交点)
$U$ を、不可算基数 $\kappa$ 上の非主 $\kappa$ 完全限外フィルターとする。この場合、$U$ 内のセットの各シーケンス $(X_\alpha)_{\alpha < \kappa}$ の対角交点が $U$ にある場合に限り、$U$ は正常です。
:::

::: proof
$U$ を正規とし、各 $\alpha < \kappa$ を $X_\alpha \in U$ とし、$X$ を対角交点とします。 $X \notin U$ だとします。 $\xi \notin X$ の場合、$f(\xi)$ を $\xi \notin X_\alpha$ を含む最小の $\alpha < \xi$ とします。 $\xi \in X$の場合は$f(\xi) = 0$とします。次に、大規模セット $\kappa \setminus X$ 内のすべての $\xi$ に対する $f(\xi) < \xi$。したがって、$\{\xi : f(\xi) = \gamma\}$ が大きいような $\gamma$ があります。このセットと$\kappa \setminus X$は交差部分が大きく、$X_\gamma$とは切り離されています。つまり、$X_\gamma \notin U$、矛盾しています。

逆に、斜め交差点の下で $U$ を閉じ、$A = \{\alpha : f(\alpha) < \alpha\} \in U$ とします。どの集合 $\{\alpha : f(\alpha) = \gamma\}$ も大きくないとします。次に、$\gamma < \kappa$ ごとに $X_\gamma = \{\alpha : f(\alpha) \ne \gamma\} \in U$ になります。これらのセットの対角交点 $X$ は大きいため、$\alpha \in A \cap X$ があります。それぞれの $\gamma < \alpha$ には $\alpha \in X_\gamma$ があるため、$f(\alpha) \ne \gamma$ になります。したがって、$\alpha \in A$ に対して $f(\alpha) \ge \alpha$ となります。
:::

@def:msbl-measurable からの限外フィルターは正常である必要はありません (質問 1 を確認してください)。しかし、いつでも修復することができます。

## 各測定可能な基数には通常の限外フィルターがあります

関数 $f : \kappa \to \kappa$ を見てください。定数関数は小さいです。恒等性は小さいものではありません。それは、大規模な集合の各定数関数の上にあります。そのアイデアは、すべての定数を超えた *最小* 関数を取得し、それがアイデンティティであるかのように装うことです。

::: theorem thm:msbl-normal (通常の限外フィルターは存在します)
測定可能な各基数には通常の限外フィルターがあります。
:::

::: proof
$U$ を $\kappa$ 上の非プリンシパル $\kappa$ 完全限外フィルターとします。 $f, g : \kappa \to \kappa$ の場合、$\{\xi : f(\xi) < g(\xi)\} \in U$ の場合は $f <_U g$ と書きます。セクション 10.1 までに、$U$ は可算的に完全であるため、無限シーケンス $f_0 >_U f_1 >_U f_2 >_U \dots$ は存在しません。

*関数 $h$。* $\mathcal{F}$ を、各 $\gamma < \kappa$ の $\{\xi : f(\xi) > \gamma\} \in U$ となるようなすべての $f : \kappa \to \kappa$ のセットとします。 $\{\xi : \xi \le \gamma\}$ の要素は $\kappa$ よりも少ないため、ID は $\mathcal{F}$ にあります。したがって、$g <_U h$ を満たす $g \in \mathcal{F}$ がないような $h \in \mathcal{F}$ が存在します。それ以外の場合は、$\mathcal{F}$ で段階的に無限減少シーケンスを選択することもできます。

*限外フィルター $D$。* $D$ を $h$ の下の $U$ のイメージとします。
$$ D = \{X \subseteq \kappa : h^{-1}(X) \in U\} . $$ {#eq:msbl-image}
プリイメージは交差と補数を考慮するため、$D$ は $\kappa$ 上の $\kappa$ 完全なウルトラフィルターです。 $\gamma < \kappa$ の場合、セット $h^{-1}(\{\gamma\})$ は大きなセット $\{\xi : h(\xi) > \gamma\}$ から独立しています。したがって、$\{\gamma\} \notin D$ および $D$ は非プリンシパルです。

※$D$が正常です※ $f : \kappa \to \kappa$を$\{\alpha : f(\alpha) < \alpha\} \in D$とします。 $D$ の定義により、これは $\{\xi : f(h(\xi)) < h(\xi)\} \in U$、つまり $f \circ h <_U h$ を意味します。 $h$ を選択したため、関数 $f \circ h$ は $\mathcal{F}$ にはありません。つまり、$\{\xi : f(h(\xi)) \le \gamma\} \in U$ を含む $\gamma < \kappa$ があり、これは $\{\alpha : f(\alpha) \le \gamma\} \in D$ を意味します。このセットは、$\{\alpha : f(\alpha) = \delta\}$ と $\delta \le \gamma$ のセットを組み合わせたものです。これらは $\kappa$ セットよりも少ないため、そのうちの 1 つは $D$ にあります。
:::

証明では、最後のステップで $\kappa$ 完全性を使用し、$h$ を見つけるために可算完全性を使用しました。関数 $h$ をもう一度見てみましょう。セクション 10.5 では、ウルトラフィルター $U$ は宇宙のウルトラパワーを与え、そこでの $h$ は順序数 $\kappa$ を表します。

通常の限外フィルターのセットはどのように見えますか? $C$ を $\kappa$ の [[club-set|club]] とします。次に、$C$ はそれぞれの通常の限外フィルター (@exr:msbl-club) にあります。したがって、通常の限外フィルターの各セットは各クラブと接触し、固定されています。

## 同種集合

集合 $A$ と数値 $n$ の場合、$[A]^n$ を、正確に $n$ 要素を持つ $A$ のすべてのサブセットの集合とし、$[A]^{<\omega}$ を $A$ のすべての有限サブセットの集合とします。 *coloring* は $[A]^n$ または $[A]^{<\omega}$ の関数であり、その値は色と呼ばれます。 $[H]^n$ のすべてのメンバーが同じ色を持っている場合、セット $H \subseteq A$ は $[A]^n$ のカラーリングに対して *均一* です。ラムジーの定理 (@thm:club-ramsey) は、自然数と有限の多くの色のペアに対する無限の同次集合を与えます。

不可算集合には不可算な同次集合が存在しますか?一般的には、たとえ 2 色の場合であっても、そうではありません。

::: example ex:msbl-sierpinski (可算序数のペアの色分け)
$\alpha < \omega_1$ には、$\aleph_1$ 異なる実数 $r_\alpha$ を選択してください。 $\alpha < \beta < \omega_1$ の色の場合、$\{\alpha, \beta\}$ のペアは、$r_\alpha < r_\beta$ の場合は *白*、$r_\alpha > r_\beta$ の場合は *黒* になります。したがって、白のペアは 2 つの命令が一致すると言い、黒のペアは一致しないと言います。無数の $H \subseteq \omega_1$ は同種ではないと主張します。

$H$ が不可算で、そのペアがすべて白であるとします。次に、$\alpha \mapsto r_\alpha$ は $H$ で増加しています。 $\alpha \in H$ の場合、$\alpha'$ を $H$ の次の要素にします。 $\alpha \in H$ の開いた区間 $(r_\alpha, r_{\alpha'})$ は空ではなく、ペアごとに素です。それぞれに有理数が含まれており、これらの数は異なります。つまり、$H$ は可算であり、矛盾しています。すべてのペアが黒の場合は、同様に番号 $-r_\alpha$ を使用します。
:::

このカラーリングはWacław Sierpiński [@sierpinski1933]によるものです。これは、最大 $2^{\aleph_0}$ 順序数の任意のセットのペアに対して機能します。したがって、良好な分割プロパティを持つ基数は大きくなければなりません。測定可能な基数の場合、私たちが期待できる最良の特性は真であり、均質な集合は限外フィルター内でも均一です。

::: theorem thm:msbl-rowbottom (列底)
$U$ を $\kappa$ 上の通常の限外フィルターとし、$\gamma < \kappa$ とします。

1. $n \ge 1$ と $F : [\kappa]^n \to \gamma$ とします。次に、$F$ と同種のセット $H \in U$ があります。
2. $F : [\kappa]^{<\omega} \to \gamma$ にしましょう。次に、各 $n$ について、$[H]^n$ のすべてのメンバーが同じ色を持つようなセット $H \in U$ があります。 $H$ の有限サブセットの色は、その要素の数にのみ依存します。
:::

::: proof
これはこのセクションの最も難しい証明です。最初に読むときはスキップできます。

*パート 1.* 固定 $U$ とすべての関数 $F$ に対して、$n$ で帰納法を使用します。 $n = 1$ の場合、関数 $F$ は $\kappa$ を最大 $|\gamma|$ 部分に分割します。これは$\kappa$より小さいので、1つの部品が大きくなります。

$n$ についてはこの主張が true であり、$F : [\kappa]^{n + 1} \to \gamma$ については true であるとします。各 $\alpha < \kappa$ に対して、セット $x \in [\kappa]^n$ のカラーリング $F_\alpha$ を定義します。
$$ F_\alpha(x) = F(\{\alpha\} \cup x) \quad \text{if all elements of } x \text{ are above } \alpha, $$ {#eq:msbl-スライス}
もう一方の $x$ の場合は $F_\alpha(x) = 0$。帰納法仮説により、$F_\alpha$ に対して同種の集合 $H'_\alpha \in U$ が存在します。 $H_\alpha = \{\xi \in H'_\alpha : \xi > \alpha\}$にしましょう。このセットは$U$にもあります。 $c(\alpha)$ を $F_\alpha$ が $[H_\alpha]^n$ 上で持つ色とします。

関数 $c : \kappa \to \gamma$ は、$\kappa$ を $\kappa$ よりも少ない部分に分割します。したがって、すべての $\alpha \in A$ には、カラー $c_0$ と $c(\alpha) = c_0$ を備えたセット $A \in U$ があります。 $X$ を集合 $H_\alpha$ の対角交点とし、$H = A \cap X$ とします。 @prop:msbl-diagonal により、セット $H$ は $U$ に含まれます。

$H$ が $F$ に対して同次であることを示します。 $\alpha < \alpha_1 < \dots < \alpha_n$ を $H$ の要素とする。それぞれの $i$ には $\alpha_i \in X$ と $\alpha < \alpha_i$ があるため、$\alpha_i \in H_\alpha$ になります。したがって、
$$ F(\{\alpha, \alpha_1, \dots, \alpha_n\}) = F_\alpha(\{\alpha_1, \dots, \alpha_n\}) = c(\alpha) = c_0 , $$
$\alpha \in A$以来。

*パート 2.* 各 $n \ge 1$ について、パート 1 は、$F$ から $[\kappa]^n$ までの制限に対して同種のセット $H_n \in U$ を提供します。 $H = \bigcap_{n \ge 1} H_n$にしましょう。 $U$は可算完了なので、$H \in U$。 $n = 0$ の場合は空集合のみです。
:::

@fig:msbl-rowbottom は、ポイントからペアへのステップを示します。各 $\alpha$ に対して、限外フィルターは $\alpha$ の右側にある大きなセット $H_\alpha$ を選択し、その上で $\alpha$ は 1 つの色だけを認識します。対角線の交差は、これらすべての選択肢を組み合わせたものです。

::: figure fig:msbl-rowbottom {fig=f9-msbl-rowbottom width=0.9}
段階的に一定になるペアの色付け。 $\alpha$ の行は、$\alpha$ が 1 色のペアを持つ $H_\alpha$ の点をマークします。対角線の交点の点 $\beta$ が $\alpha < \beta$ のすべての行にマークされます。最後のステップでは、行が同じ色の点だけを保持します。
:::

セクション 10.6 で説明するように、$\mathbf{L}$ にはそのような基数はありません。実際、そこでは弱い分割プロパティで十分です。パート 2 のように、各カラーリングの数え切れない均一なセットです。これが、Frederick Rowbottom が Scott の定理 [@rowbottom1971] を改良した方法です。

::: check chk:msbl-normal
1. $U$ を $\kappa$ の通常の限外フィルターとします。 $f(\alpha) = \alpha + 1$ とし、$D$ を $f$ の下の $U$ のイメージとします。 $D$ が非プリンシパルかつ $\kappa$-complete であり、正常ではないことを示します。 ($D$ のセットで回帰的な関数はどれですか?)
2. @thm:msbl-normal の証明で、$U$ がすでに正常である場合、$h$ は何ですか?
3. @ex:msbl-sierpinski の色付けに対して、@thm:msbl-rowbottom の証明が失敗するのはどこですか?
4. @thm:msbl-rowbottom には無限に多くの色が存在する可能性がありますか? $\kappa$カラーはありますか？
:::
