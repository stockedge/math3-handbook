---
title: 演習
---

特に断りのない限り、$\mathbb{B}$ は $0 \ne 1$ を含む完全なブール代数であり、$\sigma$、$\tau$ は @ex:fpax-membership の名前です。

::: exercise exr:fpax-tree-three {level=1}
各セットの各要素が 1 つの分岐を持つ順序 $3 = \{0, 1, 2\}$ のツリーを描画します。それは何点ですか？順序数 $n$ の数字を推測し、証明してください。
:::

::: exercise exr:fpax-tree-one {level=1}
ルートに異なるインデックス タイプを持つセット $\{0\}$ の 2 つのツリーを指定します。それらが集合として等しいことを定義によって証明します。
:::

::: exercise exr:fpax-reflexive {level=1}
代数 $\{0, a, b, 1\}$ の上に $\rho = \{(\emptyset, a), (\check{1}, b)\}$ を置きます。 $\lVert \emptyset \in \rho \rVert$ と $\lVert \check{1} \in \rho \rVert$ を計算します。次に、定義から $\lVert \rho = \rho \rVert$ を計算します。
:::

::: exercise exr:fpax-pairing-data {level=1}
ペアの公理を内側から数えた数字で書きます。次に、$\forall$、$\neg$、$\leftrightarrow$、$\vee$ のみを使用して、$\exists$ を使用せずに書き込みます。量化子はいくつありますか?
:::

::: exercise exr:fpax-tree-ext {level=2}
木の拡張性の公理を証明します。各ツリー $z$ が $y$ の要素であると同時に $x$ の要素である場合、$x$ と $y$ はセットとして等しくなります。
:::

::: exercise exr:fpax-three-atoms {level=2}
$\mathbb{B}$ を $\{1, 2, 3\}$ のすべての部分集合の代数とする。 $\sigma = \{(\emptyset, \{1\})\}$ と $\tau = \{(\emptyset, \{1, 2\}), (\sigma, \{2, 3\})\}$ にしましょう。 $\lVert \sigma \in \tau \rVert$ と $\lVert \emptyset \in \tau \rVert$ を計算します。 3 つのワールドそれぞれで結果を確認してください。
:::

::: exercise exr:fpax-eight-names {level=2}
条件の代わりに $\{0, a, b, 1\}$ の要素を含むセクション 5.1 の 8 つの名前を取得します。$S \subseteq \{1, a, b\}$ の場合は $\sigma_S = \{(\emptyset, s) : s \in S\}$ にし、$\bar{S} = \bigvee S$ にします。 $\lVert \sigma_S = \sigma_T \rVert$ が $(\bar{S} \Rightarrow \bar{T}) \wedge (\bar{T} \Rightarrow \bar{S})$ であることを示します。これらの名前については、@prop:fpax-bvm-equality のパート 1 ～ 3 を確認してください。 $64$ ペアのうちのいくつが値 $1$ になりますか?
:::

::: exercise exr:fpax-bounded {level=2}
@lem:fpax-bounded の 2 番目の公式を証明します。次に、$\lVert \forall x \in \tau\ (x \in \sigma) \rVert$ を計算します。
:::

::: exercise exr:fpax-supremum {level=2}
@prop:fpax-forcing-valuesを証明してください。最初に $S \subseteq \mathbb{B}$ および $v, w \in \mathbb{B}$ を表示します。

1. $e(p) \le \bigvee S$ 一部の $s \in S$ の $e(q) \le s$ を含むすべての $q$ のセットが $p$ よりも低い場合に限ります。
2. $e(q) \le v$ を持つ各 $q \le p$ に $e(q) \le w$ がある場合に限り、$e(p) \le (v \Rightarrow w)$。
:::

::: exercise exr:fpax-union {level=2}
@thm:fpax-bvm-zfc の共用体名が正しいことを証明します。完全なブール代数のどの法則を使用しますか?
:::

::: exercise exr:fpax-maximum {level=2}
最大原理 @lem:fpax-maximum を証明してください。値 $\lVert \varphi(\tau) \rVert$ をリスト $(v_\xi)_{\xi < \lambda}$ として書き込み、$a_\xi = v_\xi \wedge \neg \bigvee_{\eta < \xi} v_\eta$ を見てください。
:::

::: exercise exr:fpax-con {level=2}
Lean は、モデル `ZFSet.{0}` を使用して、ZFC が一貫していることを証明します。このモデルはどの宇宙のものですか?これが @thm:inc-second と矛盾しないのはなぜですか?この定理は、Lean内部のLeanの一貫性の証明について何を示していますか?
:::

::: exercise exr:fpax-atomic {level=3}
$\mathbb{B}$ を空ではない集合 $I$ のすべての部分集合の代数とする。 $i \in I$ と名前の場合は $\sigma$ を $\sigma_i = \{\pi_i : (\pi, A) \in \sigma,\ i \in A\}$ にします。 $\varphi(\sigma_i)$ が true の場合にのみ、各式 $\varphi$: $i \in \lVert \varphi(\sigma) \rVert$ を表示します。 CHの値は何ですか?なぜそのような代数は自立に役立たないのでしょうか?
:::

::: exercise exr:fpax-foundation {level=3}
基礎の公理の値が $1$ であることを証明します。
:::

::: exercise exr:fpax-ultrafilter {level=3}
$U$ を $\mathbb{B}$ の限外フィルターにします。名前については、$\lVert \sigma = \tau \rVert \in U$ の場合は $\sigma \sim \tau$、$\lVert \sigma \in \tau \rVert \in U$ の場合は $\sigma \mathrel{E} \tau$ とします。値が $U$ にある場合に限り、文が構造 $(\mathbf{V}^{\mathbb{B}}, \sim, E)$ 内で true であることを示します。最大原理はどこで使用されますか? $E$ には十分な根拠が必要ですか?
:::

::: exercise exr:fpax-replacement {level=4 source=werner1997}
この演習はガイド付きのディスカッションです。 $f$ を $\mathcal{U}$ 上の集合から $\mathcal{U}$ 上の集合への関数とし、$x$ をツリー $(x_i)_{i : \alpha}$ の集合とする。

1. $f$ が等価性を尊重するツリー上の関数 $F$ から派生したとします。 $x$ の画像が $\mathcal{U}$ 上のセットであることを選択の余地なく証明します。
2. 型理論には、$\mathcal{U}$ のインデックス型を持つファミリーに対する選択公理があると仮定します。 $x$ の画像が *各* $f$ のセットであることを証明してください。
3. 選択公理がない場合、2 の議論はどこで止まるのでしょうか?
4. 十分な弱い公理を探してください。それは何を選択しなければならないのでしょうか？
:::

::: exercise exr:fpax-table {level=2 compute=true}
代数 $\{0, a, b, 1\}$ を考えてみましょう。 $N_1$ を $\{(\emptyset, v)\}$ と $v \in \mathbb{B}$ の名前のセットとし、$N_2$ を $N_1$ から $\mathbb{B}$ までの名前として読み取った関数のセットとします。したがって、$N_2$ には $256$ という名前があります。 $N_2$ からすべてのペアに対して $\lVert \sigma = \tau \rVert$ を計算します。各値はどのくらいの頻度で発生しますか?リレーション $\lVert \sigma = \tau \rVert = 1$ は $N_2$ をいくつのクラスに分割しますか?番号を説明してください。
:::

::: exercise exr:fpax-delta-pairs {level=2 lean=true}
2 つの要素を含む不可算集合族に対する Δ 系の補題を、最初は紙上で、次にLeanで証明します。 `delta_system` は使用しないでください。
:::

## それについて話してください

- *友達に説明してください。* コンピューターは校正刷りをチェックするときに何をチェックしますか?また、人は何を読まなければなりませんか?
- 審判は 80 ページの証明付き論文と、コンパイルされた Lean 形式のファイルを受け取ります。審判は何をすべきでしょうか？
- *教えてください。* $\mathbb{B} = \{0, a, b, 1\}$ と 2 つのグループでクラスを受講してください。 1 つのグループはワールド $a$ で動作し、もう 1 つのグループはワールド $b$ で動作します。両方に同じ名前を付けて、それらのセットを比較させます。
- 証明アシスタントでイーストンの定理を証明するには、2 つの方法のうちどちらを選択しますか?またその理由は何ですか?
