---
title: 他のサイズとより強力な公理
---

実数に関する多くの質問では、何らかのプロパティを持つ実数セットの最小サイズが求められます。答えは、最大でも $2^{\aleph_0}$ の数えられない基数です。このような 4 つの数値を見てから、$\mathrm{MA}(\aleph_1)$ よりも強力な 2 つの公理を見ていきます。

## 四人の枢機卿

$f, g \in \omega^\omega$ の場合、有限多数の $n$ を除くすべての $f(n) \le g(n)$ の場合は $f \le^* g$ と書きます。 $A, B \subseteq \omega$ の場合、$A \setminus B$ が有限の場合は $A \subseteq^* B$ と書きます。どちらの関係も推移的です。

::: definition def:itma-characteristics (4つの特徴)
1. すべての $f \in F$ に対して $f \le^* g$ を持つ $g \in \omega^\omega$ がある場合、セット $F \subseteq \omega^\omega$ は *制限付き* になります。 **境界番号** $\mathfrak{b}$ は、境界のないセット $F \subseteq \omega^\omega$ の最小サイズです。
2. 各 $g \in \omega^\omega$ に $g \le^* f$ を含む $f \in F$ がある場合、セット $F \subseteq \omega^\omega$ は *優勢* です。 **支配的な数** $\mathfrak{d}$ は、支配的なセットの最小サイズです。
3. $\omega$ のサブセットのファミリー $\mathcal{F}$ は、そのメンバーの有限多数の各交差が無限である場合、*強い有限交差特性*を持ちます。 $\mathcal{F}$ の *疑似交差* は、各 $B \in \mathcal{F}$ に対する $A \subseteq^* B$ を含む無限集合 $A \subseteq \omega$ です。 *擬似交差番号* $\mathfrak{p}$ は、強い有限交差特性を持ち、擬似交差を持たないファミリーの最小サイズです。
4. *タワー* は、擬似交差を持たない $\alpha < \beta < \lambda$ の $A_\beta \subseteq^* A_\alpha$ を含む $\omega$ の無限サブセットのシーケンス $(A_\alpha)_{\alpha < \lambda}$ です。 *タワー番号* $\mathfrak{t}$ は、タワーの最小の長さ $\lambda$ です。塔の最後の部分が塔であるため、これは枢機卿です。

この種の基数は **連続体の基本特性** と呼ばれます。つまり、可算族が持たない何らかの性質を持つ、実数族または実数の集合の最小サイズです。
:::

::: theorem thm:itma-inequalities (四枢機卿の順番)
$$ \aleph_1 \le \mathfrak{p} \le \mathfrak{t} \le \mathfrak{b} \le \mathfrak{d} \le 2^{\aleph_0} . $$ {#eq:itma-inequalities}
:::

::: proof
*$\aleph_1 \le \mathfrak{p}$.* $B_0, B_1, \dots$ を、強い有限交差特性を持つ一連の集合とする。 $k_0 < k_1 < \dots$ と $k_n \in B_0 \cap \dots \cap B_n$ を選択します。すべての $n \ge m$ の $k_n \in B_m$ であるため、$\{k_n : n \in \omega\}$ は擬似交差です。

*$\mathfrak{p} \le \mathfrak{t}$.* $(A_\alpha)_{\alpha < \mathfrak{t}}$ を塔とします。 $\alpha_1 < \dots < \alpha_m$にしましょう。すると、$A_{\alpha_m}$ は無限大となり、有限集合までの各 $A_{\alpha_i}$ に含まれます。したがって、$A_{\alpha_i}$ の交点は無限になります。ファミリ $\{A_\alpha : \alpha < \mathfrak{t}\}$ は強い有限交差特性を持ち、擬似交差はありません。つまり、少なくとも $\mathfrak{p}$ メンバーがいます。

*$\mathfrak{t} \le \mathfrak{b}$.* この部分にも塔があることが示されています。 $\{f_\alpha : \alpha < \mathfrak{b}\}$ を有界のないセットとする。各 $f_\alpha$ をより大きな関数に置き換えることができるため、各 $f_\alpha$ は厳密に増加していると仮定できます。再帰によって $\alpha \le \mathfrak{b}$ に対して無限集合 $A_\alpha \subseteq \omega$ を、$\alpha < \beta$ に対して $A_\beta \subseteq^* A_\alpha$ を選択しようとします。 $A_0 = \omega$にしましょう。 $A_\alpha$ が与えられた場合、次のような無限の $A_{\alpha + 1} \subseteq A_\alpha$ を選択します。
$$ f_\alpha(a) < a' \quad \text{for all consecutive elements } a < a' \text{ of } A_{\alpha + 1} . $$ {#eq:itma-gaps}
これは可能です。$a$ の後に、$a$ および $f_\alpha(a)$ よりも大きい $A_\alpha$ の要素を取得します。極限 $\alpha$ の場合、$A_\alpha$ を $\{A_\beta : \beta < \alpha\}$ の疑似交差 (存在する場合) にします。何もない場合、$(A_\beta)_{\beta < \alpha}$ は長さ $\alpha \le \mathfrak{b}$ のタワーとなり、完了です。

再帰が決して止まらないと仮定します。 $A = A_{\mathfrak{b}}$ とし、$g(n)$ を $n$ より大きい $A$ の 2 番目の要素とします。 $\alpha < \mathfrak{b}$にしましょう。 $A \subseteq^* A_{\alpha + 1}$ 以降、すべての大きな $n$ について、$n$ より上の $A$ の要素は $A_{\alpha + 1}$ にあります。 $a < g(n)$ をそのうちの最初の 2 つとし、$a'$ を $A_{\alpha + 1}$ の $a$ の次の要素とします。それから
$$ f_\alpha(n) \le f_\alpha(a) < a' \le g(n) . $$
したがって、すべての $\alpha < \mathfrak{b}$ は $f_\alpha \le^* g$ になります。ただし、$f_\alpha$ のセットには制限がありません。これは矛盾です。

*$\mathfrak{b} \le \mathfrak{d}$.* 支配的なセット $F$ は有界ではありません。たとえば、すべての $f \in F$ に対して $f \le^* g$ を想定します。一部の $f \in F$ には $g + 1 \le^* f$ があります。したがって、一部の $n$ の場合は $g(n) + 1 \le f(n) \le g(n)$ になりますが、これは誤りです。

*$\mathfrak{d} \le 2^{\aleph_0}$.* セット $\omega^\omega$ が優勢です。
:::

@fig:itma-inequalities は順序を示します。 CH の下では、5 つの記号 $\le$ はすべて等価です。 MA の下では最後の 4 つです。

::: proposition prop:itma-ma-characteristics (MA の下にある 4 人の枢機卿)
$\mathrm{MA}(\kappa)$ は $\kappa < \mathfrak{p}$ を意味します。したがって、$\mathrm{MA}$ の下には $\mathfrak{p} = \mathfrak{t} = \mathfrak{b} = \mathfrak{d} = 2^{\aleph_0}$ があります。
:::

::: proof
$\mathcal{F}$ を、強い有限交差特性を持つ最大 $\kappa$ セットのファミリーとする。条件は有限集合 $s \subseteq \omega$ と有限 $E \subseteq \mathcal{F}$ のペア $(s, E)$ です。それぞれの $B \in E$ を $s \subseteq s'$、$E \subseteq E'$、$s' \setminus s \subseteq B$ とする場合は $(s', E') \le (s, E)$ とします。同じ$s$の条件は互換性があるため、ポセットにはcccが付いています。 $B \in \mathcal{F}$ の場合、$B \in E$ との一連の条件が密になっています。 $n \in \omega$ の場合、$E$ のメンバーの共通部分が無限であるため、$s$ に少なくとも $n$ 要素がある条件のセットは密です。これらのセットを満たすフィルターは、すべての $s$ の和集合である無限セット $A$ を与えます。 $(s, E)$ がフィルター内にあり、$B \in E$ がある場合は、$A \setminus s \subseteq B$ になります。したがって、$A$ は $\mathcal{F}$ の擬似交差です。
:::

::: figure fig:itma-inequalities {fig=f9-itma-inequalities width=0.95}
枢機卿の命令。矢印は$\le$を意味します。 $\mathfrak{p}$ と $\mathfrak{t}$ の間のマークは、Malliaris と Shelah の定理を表します。つまり、2 つは等しいです。
:::

## 3つのモデル

コーエン モデルには、もう 1 つの事実が必要です。

::: proposition prop:itma-suslin-stays (生き残ったサスリンの木)
$T \in M$ を $M$ の通常の Suslin ツリーとし、$\mathbb{P} \in M$ が $M$ の Knaster プロパティを持つようにします。 $G$ が $M$ ではなく $\mathbb{P}$ 上でジェネリックである場合、$T$ は $M[G]$ の Suslin ツリーになります。
:::

::: proof
ポセットには ccc があるため、$\omega_1$ は両モデルで同じで、$T$ の高さは $\omega_1$ のままです。 @lem:gchl-chain-antichain によって、$T$ が $M[G]$ に数えられないアンチチェーンを持たないことを示すのに十分です。それが 1 つあるとします。次に、$\tau$ という名前と、$\tau$ を $\omega_1$ から $T$ のアンチチェーンへの 1 対 1 関数にする名前 $p \in G$ があります。 $M$ では、各 $\alpha < \omega_1$ に対して条件 $p_\alpha \le p$ と、$p_\alpha \Vdash \tau(\check{\alpha}) = \check{t}_\alpha$ を持つノード $t_\alpha$ を選択します。 Knaster プロパティにより、$M$ には数え切れない $K \subseteq \omega_1$ が存在し、$p_\alpha$ と $\alpha \in K$ はペア互換性があります。 $K$ の $\alpha \ne \beta$ の場合、$p_\alpha$ と $p_\beta$ の共通拡張により、$t_\alpha$ と $t_\beta$ はアンチチェーンの 2 つの異なるノードになります。したがって、それらは比類のないものです。したがって、$\{t_\alpha : \alpha \in K\}$ は $M$ の数えられないアンチチェーンです。これは、$T$ の選択と矛盾します。
:::

::: example ex:itma-models (モデルの表)
$M$ を ZFC および $\mathbf{V} = \mathbf{L}$ の可算推移モデルとする。表の最初の行は $M$ についてです。 2 行目は、$\operatorname{Fn}(\omega_2 \times \omega, 2)^M$ の汎用 $G$ の $M[G]$ についてです。 3段目は$\kappa = \omega_2^M$の@thm:itma-solovay-tennenbaumのモデルについてです。

|モデル | $2^{\aleph_0}$ |チ | ◊ | ＳＨ | $2^{\aleph_1}$ | |
|---|---|---|---|---|---|---|
| $\mathbf{V} = \mathbf{L}$ | $\aleph_1$ |本当 |本当 |偽 | | |
|コーエンモデル | $\aleph_2$ |偽 |偽 |偽 | $\aleph_2$ | |
| $\mathrm{MA}$ および $2^{\aleph_0} = \aleph_2$ | |偽 |偽 |本当 | | |

*最初の行。* GCH と ◊ は true (@thm:gchl-gch、@thm:gchl-diamond)、Suslin ライン (@cor:gchl-suslin-in-l) があります。 CHの下に$\mathfrak{b} = \aleph_1$があります。

*2 行目。* $2^{\aleph_0} = \aleph_2$ by @thm:cnch-continuum。 ◊ は CH (@prop:gchl-diamond-ch) を意味するため、◊ は false です。ポセットには Knaster プロパティ (@prop:pcar-knaster) があり、$M$ には通常の Suslin ツリーがあります。したがって、SH は @prop:itma-suslin-stays によって false になります。 @prop:pcar-power-bound とは、$2^{\aleph_1}$ は最大でも $M$ の $\aleph_2^{\aleph_1}$、つまり $\aleph_2$ です。 $\mathfrak{b}$ の場合、汎用関数 (@lem:cnch-rows) の最初の $\omega_1$ 行 $g_\alpha$ を確認し、$f_\alpha(n)$ を行 $g_\alpha$ の $n$ 番目の行の場所とします。これらの $f_\alpha$ のセットには制限がないと主張します。

$h \in \omega^\omega$ を $M[G]$ にします。 $\omega \times \omega$ のサブセットとしての $h$ には、数え切れないほど多くの条件が使用されるため、素敵な名前が付けられます。したがって、これは数え切れないほど多くの行について話しますが、一部の $\alpha < \omega_1$ はその中に含まれていません。 $G'$ を他の行の $G$ の一部とします。 @thm:pcar-product によって、$h$ は $M[G']$ 内にあり、このモデルでは、$g_\alpha$ は $\operatorname{Fn}(\omega, 2)$ の汎用フィルターによって与えられます。各 $m$ には、$f_\alpha(n) > h(n)$ を含む $n \ge m$ が含まれることが密です。少なくとも $m$ の条件を含む有限シーケンスに条件を拡張します。次の番号を $n$ とし、その前に $h(n)$ 個以上のゼロを書き込みます。したがって、$f_\alpha \le^* h$ は false です。

*3 行目。* SH は、@thm:itma-suslin によって true、$2^{\aleph_1} = 2^{\aleph_0}$ によって @thm:itma-almost-disjoint、および $\mathfrak{b} = 2^{\aleph_0}$ によって @prop:itma-ma-characteristics になります。
:::

## 私たちが述べる定理

$\mathfrak{p}$ はマーティンの公理にどの程度近いですか?同じ $S_n$ の有限個の条件が共通の拡張子を持つように、可算多くのセット $S_n$ の和集合である場合、ポーズセットは *$\sigma$ 中心* になります。 @thm:itma-almost-disjointと@prop:itma-ma-characteristicsのポーズセットはこのタイプです。ベルは、無限基数 $\kappa$ ごとに証明しました。$\kappa < \mathfrak{p}$ は、$\sigma$ 中心のポーズセット [@bell1981] の $\mathrm{MA}(\kappa)$ と同等です。

60 年以上にわたり、$\mathfrak{p} < \mathfrak{t}$ が可能かどうかは不明でした。マリアリスとシェラは ZFC で $\mathfrak{p} = \mathfrak{t}$ [@malliarisshelah2016] を証明しました。調査 [@blass2010] では、他の多くの特性が扱われます。

## 連続体を決定する 2 つの公理

$\mathrm{MA}$ は $2^{\aleph_0}$ を決定しません。これは、より多くのポーズセットのフィルターを要求すると変わりますが、$\aleph_1$ の密なセットに対してのみです。適切なポーズセットは @def:pcar-proper で定義されました。 $\omega_1$ の各定常サブセットが強制法的に定常状態に留まっている場合、ポセットは *$\omega_1$ の定常サブセットを保存*します。 ccc を持つ各ポーズセットは適切であり、適切なポーズセットは $\omega_1$ (@thm:pcar-proper) の静止サブセットを保存します。

::: definition def:itma-pfa (2 つの強制公理)
**適切な強制法公理** (PFA) は次のように述べています: $\mathbb{P}$ を適切なポーズセットとし、$\mathcal{D}$ を $\mathbb{P}$ の最大 $\aleph_1$ 密なサブセットのセットとする。次に、$\mathbb{P}$ には各 $D \in \mathcal{D}$ を満たすフィルターがあります。

**Martin の最大値** (MM) は、$\omega_1$ の静止サブセットを保存するすべてのポーズセットについて同じことを示します。
:::

したがって、MM は PFA を意味し、PFA は $\mathrm{MA}(\aleph_1)$ を意味します。私たちは証拠なしに次のように述べます。

- 「超小型基数がある」という ZFC が一貫している場合、PFA を備えた ZFC (Baumgartner、シェラの適切な強制法 [@moore2010] 理論を使用) と MM [@foremanmagidorshelah1988] を備えた ZFC も同様です。超小型基数は、第 10 章の測定可能な基数よりもはるかに大きいです。
- MM は $2^{\aleph_0} = \aleph_2$ [@foremanmagidorshelah1988] を意味します。トドルチェヴィッチとヴェリチェコヴィッチは、これには PFA で十分であることを示しました。アンケート [@moore2010] を参照してください。

したがって、どちらの公理も CH を否定します。アスペロとシンドラーは、$\mathrm{MM}^{++}$ と呼ばれる MM のより強力な形式が Woodin [@asperoschindler2021] の公理 $(*)$ を意味することを証明しました。これは、両方とも $2^{\aleph_0} = \aleph_2$ を与える 2 つの公理に関する 1990 年代の質問に答えました。

::: check chk:itma-characteristics
1. $m \in \omega$ について、集合 $B_m = \{k : 2^m \text{ divides } k\}$ のファミリーの擬似交差を見つけます。
2. ステップ $\mathfrak{t} \le \mathfrak{b}$ で、$A$ の最初の要素ではなく、$n$ の上にある 2 番目の要素を取得するのはなぜですか?
3. $\mathfrak{b} = \aleph_2$ のモデルで CH は true になりますか?表のコーエン モデルの $\mathfrak{p}$ および $\mathfrak{t}$ とは何ですか?
4. ZFC が矛盾しない場合、公理 $\mathrm{MA}$、PFA、MM のどれが CH と矛盾しますか?
:::
