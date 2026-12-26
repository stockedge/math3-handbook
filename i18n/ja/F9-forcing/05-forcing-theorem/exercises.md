---
title: 演習
---

これらの演習では、$M$ は ZFC の可算推移モデル、$\mathbb{P} \in M$ は強制法ポーズセット、$G$ は $M$ よりも $\mathbb{P}$ のジェネリックです。ポセット $\{\mathbb{1}, a, b\}$ には $a \perp b$ があり、汎用フィルター $G_a = \{\mathbb{1}, a\}$ および $G_b = \{\mathbb{1}, b\}$ が付いています。

::: exercise exr:fnam-level-three {level=1}
$\{\mathbb{1}, a, b\}$ では、$\sigma = \{(\emptyset, b)\}$、$\rho = \{(\sigma, \mathbb{1}), (\emptyset, a)\}$、$\tau = \{(\rho, \mathbb{1}), (\sigma, a), (\check{1}, b)\}$ を使用します。 $G_a$ および $G_b$ の 3 つの名前のレベルとその値を見つけます。
:::

::: exercise exr:fnam-check-two {level=1}
正規名 $\check{2}$ を、$\emptyset$、$\mathbb{1}$、中括弧およびペアのみを使用してセットとして記述します。その中に $\mathbb{1}$ は何回発生しますか?
:::

::: exercise exr:fnam-other-name {level=1}
$\mathbb{P}$ に条件 $p \ne \mathbb{1}$ があるとします。各汎用フィルターに、$\check{1}$ とは異なる名前を付け、値 $\{0\}$ を指定します。ポーズセット $\{\mathbb{1}, a, b\}$ に対して、エントリーがすべて $\mathbb{1}$ とは異なる条件を持つ 2 つ目のものを与えます。
:::

::: exercise exr:fnam-old-membership {level=1}
$x, y \in M$ にしましょう。 $x \in y$ の場合は $\mathbb{1} \Vdash \check{x} \in \check{y}$、$x \notin y$ の場合は $\mathbb{1} \Vdash \check{x} \notin \check{y}$ であることを示します。値のみを使用し、@lem:fnam-forces-rules のパート 6 は使用しません。
:::

::: exercise exr:fnam-dense-decision {level=2}
$\varphi$ を強制法言語のステートメントとします。 $D = \{p \in \mathbb{P} : p \Vdash \varphi \text{ or } p \Vdash \neg \varphi\}$ が $M$ 内にあり、開いていて密であることを示します。証明のどの部分に @thm:fnam-definability が必要ですか?
:::

::: exercise exr:fnam-or {level=2}
1. $p \Vdash \varphi$ または $p \Vdash \psi$ が $p \Vdash \varphi \vee \psi$ を暗黙的に示すことを示します。
2. ポセット、条件、およびその逆が false となる 2 つのステートメントを与えます。
3. $p$ に互換性のない拡張子が 2 つもないとします。 $p$ が 2 つのうちの 1 つを強制法する場合にのみ、$\varphi \vee \psi$ を強制法することを示します。
:::

::: exercise exr:fnam-union {level=2}
$\tau \in M^{\mathbb{P}}$ にしましょう。 @thm:fnam-zfc の証明内の共用体の名前には大きすぎる値が含まれる可能性があります。

1. これが発生する $\{\mathbb{1}, a, b\}$ の例を挙げてください。
2. 名前を示してください
$$ \nu = \{(\rho, p) : \text{there are } (\sigma, r) \in \tau \text{ and } (\rho, s) \in \sigma \text{ with } p \le r \text{ and } p \le s\} $$
各汎用フィルター $G$ の値 $\nu_G = \bigcup \tau_G$ があります。 $p = r = s$ を要求するだけでは十分ではないのはなぜですか?
:::

::: exercise exr:fnam-ordinals {level=2}
1. $\tau$ をレベル $\alpha$ の名前とします。 $\operatorname{rank}(\tau_G) \le \alpha$ を表示します。
2. 各順序数 $\alpha \in M$ にレベル $\alpha$ の名前があることを示します。 $M[G]$ の順序数が $M^{\mathbb{P}}$ の名前のレベルであると結論付けます。
3. 各 $\alpha \in M$ の $\bigl( V_\alpha \bigr)^M \subseteq \bigl( V_\alpha \bigr)^{M[G]}$ を表示します。どの $\alpha$ について、これはすべてのポーズセットの等価性になりますか?
:::

::: exercise exr:fnam-old-filter {level=2}
1. $G \in M$の場合は$M[G] = M$であることを示します。
2. $G \in M$ の場合にのみ、$M[G] = M$ を表示します。
3. $\mathbb{P}$ の各条件に 2 つの互換性のない拡張子がある場合、$M[G] \ne M$ と結論付けます。
:::

::: exercise exr:fnam-function {level=2}
$A, B \in M$ とし、$C$ を $C \in M$ の最大アンチチェーンとし、各 $q \in C$ について、$f_q: A \to B$ を $(f_q)_{q \in C} \in M$ の関数とします。名前 $\dot{f}$ とエントリ $(\operatorname{op}(\check{x}, \check{y}), q)$ を書き込みます。値は $q \in C \cap G$ のみの $f_q$ です。次に、最大のアンチチェーン $C_x$ と、各 $x \in A$ の $q \in C_x$ を含む値 $y_{x, q}$ があるときに、そのような名前を書き込みます。 2 番目のケースの値は常に $M$ ですか?
:::

::: exercise exr:fnam-count-nice {level=2}
私たちは$M$で働いています。 $\mathbb{P}$ を $|\mathbb{P}| = \lambda$ を持つ無限ポセットとし、$\mathbb{P}$ の各アンチチェーンが可算であると仮定します。

1. $\omega$ のサブセットに対して、最大でも $\lambda^{\aleph_0}$ のナイスネームが存在することを示します。
2. $\kappa$ を $M$ の無限基数とします。 $\kappa$ のサブセットに対して、最大でも $\lambda^\kappa$ のナイスネームが存在することを示します。
3. $|\mathbb{P}| = \lambda$ だけがわかっている場合、パート 1 の境界は何ですか?
:::

::: exercise exr:fnam-trivial-poset {level=2}
$\mathbb{P} = \{\mathbb{1}\}$ にしましょう。

1. 汎用フィルターと $M[G]$ を見つけます。 $\mathbb{1} \Vdash \varphi(\tau)$ とはどういう意味ですか?
2. 各名前 $\tau$ には、ちょうど 1 つの $x$ に対して $\mathbb{1} \Vdash \tau = \check{x}$ があることを示します。
3. ここで、$\mathbb{P}$ を、2 つの条件がすべて適合する任意のポーズセットとします。 $M[G] = M$ と、各ステートメントが $\mathbb{1}$ によって決定されることを示します。
:::

::: exercise exr:fnam-minimal {level=3}
$N$ を、$M \subseteq N \subseteq M[G]$ および $G \in N$ を備えた ZF の推移モデルとする。

1. $N = M[G]$ を表示します。 $N$ にはどの公理が必要ですか?
2. $\mathbb{P} = \operatorname{Fn}(\omega, 2)$ とし、$c$ を @ex:fnam-cohen-name の新しいセットとし、$N$ を $M \subseteq N$ および $c \in N$ を含む ZF の推移モデルとする。 $M[G] \subseteq N$ を表示します。したがって、$M[G]$ を $M[c]$ と書くことに意味があります。
3. $g = \bigcup G$ とし、$c_0 = \{n \in \omega : g(2n) = 1\}$ とします。 $c_0 \notin M$ を表示します。
:::

::: exercise exr:fnam-well-order {level=3}
$\tau \in M^{\mathbb{P}}$ と $\operatorname{dom}(\tau) = \{\sigma_\xi : \xi < \alpha\}$ を $M$ のリストとし、$\alpha$ を順序数とします。

1. $x \in \tau_G$ の場合、$\xi(x)$ を $(\sigma_\xi)_G = x$ を含む最小の $\xi < \alpha$ とします。 $x \prec y \iff \xi(x) < \xi(y)$ が $\tau_G$ で適切な順序を定義していることを示します。
2. 名前 $\dot{R} \in M^{\mathbb{P}}$ を書き込みます。その値は、順序ペアのセットとしてこの適切な順序になります。そのエントリ内の条件は、強制法関係を使用して定義できます。
3. $M$ は ZF のみを満たし、$\operatorname{dom}(\tau)$ は $M$ で順序が正しいとします。パート 1 と 2 では、$M[G]$ について何がわかりますか?
:::

::: exercise exr:fnam-maximum-choice {level=3}
私たちはZFで働いています。 $(X_i)_{i \in I}$ を、$I \ne \emptyset$ とペアごとに素な空でない集合の族とする。 $\mathbb{P}$ を、$I$ の要素ともう 1 つの要素 $\mathbb{1}$ を持つポーズセットとします。ここで、すべての $i \in I$ に対して $i \le \mathbb{1}$ があり、$p \le p$ 以外の関係はありません。関係 $\Vdash^*$ は、すべてのセットのクラスに対する @def:fnam-star の関係です。

1. $\tau = \{(\check{x}, i) : i \in I, x \in X_i\}$ にしましょう。 $\mathbb{1} \Vdash^* \exists x\, (x \in \tau)$ を表示します。
2. $\mathbb{1} \Vdash^* \pi \in \tau$ を持つ $\pi$ という名前があるとします。各 $i \in I$ に対して、$i \Vdash^* \pi = \check{x}$ を持つ $x \in X_i$ が 1 つだけ存在することを示します。
3. 結論: 最大原理がすべてのポーズセットに対して真である場合、選択公理は真です。
:::

::: exercise exr:fnam-delta-zero {level=4 source=kunen2011}
すべての $\Delta_0$ 式を強制法的にまとめることの 1 つの定義を次に示します。 $\ulcorner \varphi \urcorner$ を $=$、$\in$、$\neg$、$\wedge$、$\forall x \in y$ から構築された $\Delta_0$ 式のコードとし、$s$ を変数から $\mathbb{P}$ 名までの有限関数とします。 $p \Vdash^* \varphi(s)$ という数式 $F(\mathbb{P}, p, \ulcorner \varphi \urcorner, s)$ を探します。ここで、有界量化子には @prop:fnam-bounded の節があります。

1. 名前の推移集合 $T$ の場合、ドメインが $T \times T$ の場合、関数 $h$ を $T$ の *強制法テーブル* として呼び出します。
$$ h(\sigma, \tau) = \{p \in \mathbb{P} : p \Vdash^* \sigma = \tau\} . $$
ここでの「推移的」とは、$\sigma \in \operatorname{dom}(\tau)$ および $\tau \in T$ が $\sigma \in T$ を暗黙的に示すことを意味します。 $h$、$T$、$\mathbb{P}$ の要素のみを表す「$h$ は $T$ の強制法テーブルである」という条件を記述します。それが $h$、$T$、$\mathbb{P}$ の $\Delta_0$ 式であること、および 1 つの $h$ がそれを満たすことを示します。
2. 数式についても同じことを行います。部分式で閉じられたコードのセット $C$ の場合、$T$ の値を使用して、すべての $\ulcorner \varphi \urcorner \in C$ とすべての割り当て $s$ のテーブルを定義します。
3. $F$ は $\Sigma_1$ 式としても $\Pi_1$ 式としても書くことができ、ZFC は 2 つが同等であることを証明すると結論付けます。したがって、ZFC では $F$ は $\Delta_1$ であり、ZFC の推移モデルでは絶対です。
4. 表示: $\Delta_0$ 式 $\varphi$ の関係「$p \Vdash \varphi(\bar{\tau})$」は、$\mathbb{P}, \bar{\tau} \in M$ を使用する ZFC のすべての可算推移モデル $M$ で同じです。
5. 引数がすべての式 $\varphi$ に対して 1 つの式を与えないのはなぜですか?
:::

::: exercise exr:fnam-behaviours {level=2 compute=true}
$\{\mathbb{1}, a, b\}$ 上の 2 つの名前は、$G_a$ の値と $G_b$ の値が同じであれば、同じように動作します。

1. $2$ レベルの名前は最大でいくつありますか?
2. これらの名前に対して $(\tau_{G_a}, \tau_{G_b})$ という値のペアが何組発生するかを調べるプログラムを作成してください。すべての名前を 1 つずつ調べないでください。
3. 値 $(\emptyset, \emptyset)$ を持つ名前はいくつあり、値 $(2, 2)$ を持つ名前はいくつありますか?最初の数字を説明してください。
:::

::: exercise exr:fnam-lean {level=2 lean=true}
Lean では、条件のタイプ `P` に対して名前の帰納的タイプ `Name P` を定義します。条件の集合`G`の名前の値も`ZFSet`の要素として定義します。 $p \in s$ のエントリ $(\emptyset, p)$ を持つ名前は、$s$ が $G$ を満たす場合は値 $\{\emptyset\}$ を持ち、満たさない場合は値 $\emptyset$ を持つことを証明します。次に、セクション 5.1 の表の 3 行を確認します。
:::

## それについて話してください

- どのセットであるかを知らずに、そのセットのリストを書き留める方法を友人に説明してください。フィルターの代わりにワンコインのゲームを使用します。
- 「$M$の人は$M[G]$で真実を言うことができます。」これはどのような意味で正しくて、どのような意味で間違っているのでしょうか?
- *教えてください。* 「$p$ は $\varphi$ を強制法しない」と「$p$ は $\neg \varphi$ を強制法する」が異なる理由を、ポーズセット $\{\mathbb{1}, a, b\}$ で示します。
- プロジェクト: セクション 5.9 のプログラムを「$x$ は関数です」というステートメントによって拡張します。 6 つの条件を持つポセットを選択し、一部の汎用フィルターに対しては同じ値を持ち、他のフィルターに対しては同じ値を持たない、セット $2$ 上の関数の 2 つの名前を見つけます。
