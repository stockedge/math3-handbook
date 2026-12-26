---
title: 図の価値
---

ベクトル空間のカテゴリでは、積は厳密ではありません。では、$g \colon () \to b$ が $f \colon a \, b \to c$ の上に立っていて、ストランド $c$ が右側を走っている @fig:strd-value の図の値は何でしょうか?最初のステップでは、$A \otimes C$ にユニットを作成する必要があります。方法は 2 つあります。

::: figure fig:strd-value {fig=f14-strd-value width=0.95}
1 つの写真と 2 つのブラケットの選択。左: 上にストランドのないボックス $g$、ボックス $f$、およびストランド $c$。右: この写真の 2 つの合成。左のルートでは $A$ の隣にユニットを配置し、右のルートでは $C$ の隣にユニットを配置します。 $X_f$ または $X_g$ のない矢印は形式的同型写像であるため、どちらのルートも同じ射を与えます。
:::

$\mathcal{C}$ をモノイダル圏とする。このセクションでは、$r(p)$ は、すべての括弧が右側にある単語 $p$ の通常形式 (@def:mlch-word) です。オブジェクト $X_a$ と括弧で囲まれた単語 $v$ の場合、オブジェクト $v(X)$ は、$X_a$ と括弧および単位 $v$ の積です。 $\mathcal{C}$ の $\Sigma$ の代入 $X$ は、各文字のオブジェクト $X_a$ と各ボックス $f$ の射 $X_f \colon r(s(f))(X) \to r(t(f))(X)$ を持ちます。 $f \colon a \, b \to c$ の場合は $X_a \otimes X_b \to X_c$、$g \colon () \to b$ の場合は $I \to X_b$ です。

レイヤー $(u, f, v)$ の *括弧で囲まれた形式*は、$S$ の文字の括弧で囲まれた単語 $z$ と 1 つの新しい文字 $\bullet$ であり、その単純な単語は $u \bullet v$ です。括弧で囲まれた単語 $y$ の場合、$z[y]$ を $z$ とし、$\bullet$ の代わりに $y$ を置きます。この形式の *ステップ* は、$\bullet$ の場所での $X_f$ である射 $z[X_f] \colon zr(s(f))ZXQ0QXZ \to zr(t(f))ZXQ1QXZ$ と、他のすべての場所での恒等式です。 $z = (a \otimes \bullet) \otimes c$ の場合、ステップは $(1 \otimes X_f) \otimes 1$ です。

::: definition def:strd-bracketed (括弧付き複合材)
$d \colon p \to q$ をレイヤー $l_1, \dots, l_n$ を持つ図とし、$v$ と $w$ を単純な単語 $p$ と $q$ で囲まれた単語とします。 $v$ から $w$ への $d$ の *括弧で囲まれた合成* は、次の形式の射 $v(X) \to w(X)$ です。
$$ c_n \circ z_n[X_{f_n}] \circ c_{n-1} \circ \dots \circ c_1 \circ z_1[X_{f_1}] \circ c_0 , $$
ここで、$z_i$ はレイヤー $l_i$ の括弧で囲まれた形式であり、各 $c_i$ はその前後にある単語間の形式的同型です。 $n = 0$ の場合、形式的同型写像 $c_0$ です。
:::

このような複合体は存在します。$z_i$ の任意の形式、および @thm:mlch-coherence からの正式な同型写像 $c_i$ をとります。

::: theorem thm:strd-value (ダイアグラムには 1 つの値があります)
$X$ をモノイダル圏 $\mathcal{C}$ の $\Sigma$ の代入とする。 $d \colon p \to q$ を図とし、$v$ と $w$ を $\bar v = p$ と $\bar w = q$ で囲まれた単語とします。

1. $v$ から $w$ までの $d$ の括弧で囲まれた合成はすべて等しい。この射を *値* $d_{v, w}(X) \colon v(X) \to w(X)$ と呼びます。
2. $d \sim d'$の場合は$d_{v, w}(X) = d'_{v, w}(X)$。
3. $e \colon q \to q'$ および $h \colon x \to y$、および括弧で囲まれた単語 $w'$、$v_1$、$w_1$ ($q'$、$x$、$y$) の場合、
$$ (e \circ d)_{v, w'}(X) = e_{w, w'}(X) \circ d_{v, w}(X) , \qquad (d \otimes h)_{v \otimes v_1, \, w \otimes w_1}(X) = d_{v, w}(X) \otimes h_{v_1, w_1}(X) . $$
:::

::: proof
オブジェクト $X_a$ から厳密なモノイド カテゴリを構築します。 @thm:strd-free は $d$ に値を与え、括弧で囲まれた各複合値をそれと比較します。

*厳密なカテゴリ。* $\mathcal{C}_X$ に $p \in S^*$ という単語をオブジェクトとして含めます。 $\mathcal{C}_X$ の射 $p \to q$ は、$\mathcal{C}$ の射 $r(p)(X) \to r(q)(X)$ であり、構成は $\mathcal{C}$ になります。 $c_{p, q} \colon r(p) \otimes r(q) \to r(p \, q)$ を、@thm:mlch-coherence によって一意である形式的同型写像とします。 $\mathcal{C}$ の値についても書きます。 $p \otimes q = p \, q$ を設定し、$h \colon p \to p'$ と $k \colon q \to q'$ の場合は $\mathcal{C}_X$ に設定します。
$$ h \mathbin{\underline{\otimes}} k = c_{p', q'} \circ (h \otimes k) \circ c_{p, q}^{-1} . $$
合成の途中に $c_{p', q'}^{-1} \circ c_{p', q'} = 1$ があるため、これは $\mathcal{C}$ の交換則による関手です。これは厳密に結合的です。3 番目の射 $l$ の場合、2 つの積は $(h \otimes k) \otimes l$ と $h \otimes (k \otimes l)$ であり、それぞれ 2 つの形式的同型の間にあります。 $\alpha$ の自然性により、これら 2 つは連想子のみが異なり、同じ単語間の形式的同型は @thm:mlch-coherence によって等しくなります。同様に、$c_{p, ()} = \rho$ であるため、$h \mathbin{\underline{\otimes}} 1_{()} = h$ は $\rho$ の自然性から導き出され、$1_{()} \mathbin{\underline{\otimes}} h = h$ は $\lambda$ の自然性から導き出されます。したがって、$\mathcal{C}_X$ は厳密なモノイド カテゴリです。

*厳密な値。* $\mathcal{C}_X$ のオブジェクトとしての文字 $a$ と、$\mathcal{C}_X$ の射 $X_f \colon s(f) \to t(f)$ は、$\mathcal{C}_X$ 内の $\Sigma$ の代入です。 @thm:strd-free により、$D(p) = p$ および $D(f) = X_f$ を伴う厳密なモノイド関手 $D \colon \mathcal{D}(\Sigma) \to \mathcal{C}_X$ が存在します。射 $D(d) \colon r(p)(X) \to r(q)(X)$ は、$d$ のクラスにのみ依存します。レイヤーの場合は、$D(u, f, v) = 1_u \mathbin{\underline{\otimes}} X_f \mathbin{\underline{\otimes}} 1_v$。定義により、これは 2 つの正式な同型の間の、単語 $r(u) \otimes (\bullet \otimes r(v))$ 上の $1 \otimes (X_f \otimes 1)$ です。

*1 つのレイヤーの比較。* $z$ を $(u, f, v)$ の括弧付き形式とします。文字 $S \cup \{\bullet\}$ 上の単語 $z$ および $r(u) \otimes (\bullet \otimes r(v))$ は、同じ単純な単語 $u \bullet v$ を持ちます。したがって、それらの間には形式的同型があり、$\bullet$ (@cor:mlch-diagrams) の場所にあるオブジェクトでは自然です。射 $X_f$ における自然性は、$z[X_f]$ が 2 つの形式的同型の間の $1 \otimes (X_f \otimes 1)$ であることを示します。 $\bullet$ の代わりに $r(s(f))$ または $r(t(f))$ という単語を置くと、形式的同型写像は形式的なままになります。したがって、形式同型 $k$ および $k'$ を持つ $z[X_f] = k' \circ D(u, f, v) \circ k$ です。

*結論* これを各レイヤーの@def:strd-bracketedのコンポジットに挿入します。 2 つの隣接する射 $D(l_i)$ と $D(l_{i+1})$ の間には、$r(p_i)$ から $r(p_i)$ までの形式的同型の合成が存在します。ここで、$p_i$ は 2 つの層の間の単語です。 @thm:mlch-coherence がアイデンティティです。残るのは
$$ c' \circ D(l_n) \circ \dots \circ D(l_1) \circ c = c' \circ D(d) \circ c , $$ {#eq:strd-value-formula}
形式的同型は $c \colon v \to r(p)$ および $c' \colon r(q) \to w$ です。繰り返しますが、彼らはユニークです。したがって、@eq:strd-value-formula の右側は、$v$、$w$、および $d$ のクラスにのみ依存します。これにより、パート 1 と 2 が証明されます。

パート 3 では、$v$ から $w$ までの $d$ の括弧で囲まれた合成と、それに続く $w$ から $w'$ までの $e$ の 1 つが、$e \circ d$ の 1 つになります。射 $d_{v, w}(X) \otimes h_{v_1, w_1}(X)$ は $(1 \otimes h_{v_1, w_1}(X)) \circ (d_{v, w}(X) \otimes 1)$ です。両方の因子を書き出すと、各ステップは右側にもう 1 つの因子 $v_1$ または左側に $w$ を取得します。つまり、これは $d \otimes h$ のブラケット付き合成です。
:::

単位は言葉を通して入ります。ボックスに空のソースがある場合、$r(s(f)) = I$、および $\lambda^{-1}$ または $\rho^{-1}$ との形式同型写像によりこのユニットが作成されます。

::: example ex:strd-three-values (3 つのカテゴリに 1 つの写真)
@ex:strd-cup のように、$f \colon a \to ()$ を $g \colon () \to b$ の上に立たせます。値は$X_g \circ X_f \colon X_a \to I \to X_b$です。

1. $(\mathsf{Vect}_K, \otimes, K)$ では、ボックス $f$ は線形形式であり、$g$ はベクトル $y = X_g(1)$ です。値は $x \mapsto X_f(x) \, y$ で、ランクが最大 1 の線形マップです。
2. $(\mathsf{Set}, \times, 1)$ には 1 つのマップ $X_a \to 1$ があり、$g$ は $X_b$ の要素 $y$ です。値は定数マップ $y$ です。
3. 素結合の $\mathsf{Set}$ では、単位は $\emptyset$ (@ex:mnct-union) です。マップ $X_a \to \emptyset$ は $X_a = \emptyset$ に対してのみ存在し、値は空のマップになります。
:::

## 健全性と完全性

2 つの図は、同じソースと同じターゲットを持つ場合、*並列*になります。

::: corollary cor:strd-sound (画像間の等式は真です)
$X$ をモノイダル圏 $\mathcal{C}$ の $\Sigma$ の代入とする。 $R$ を、$X$ の下で同じ値を持つ並列図のペア $(d_i, e_i)$ のセットとする。有限のステップを経てダイアグラム $d$ からダイアグラム $d'$ に到達し、各ステップが交換移動であるか、隣接するレイヤー $x \cdot d_i \cdot y$ を $x \cdot e_i \cdot y$ に置き換えるか、またはその逆であるとします。次に、ソースとターゲットの括弧で囲まれたすべての単語 $v$ および $w$ を $d_{v, w}(X) = d'_{v, w}(X)$ とします。
:::

::: proof
@eq:strd-value-formula により、@thm:strd-value の証明の厳密関手 $D$ に対する $D(d) = D(d')$ を示すだけで十分です。移動しても$D(d)$は変化しません。 $D(d_i) = D(e_i)$ と仮定すると、$D(x \cdot d_i \cdot y) = 1_x \mathbin{\underline{\otimes}} D(d_i) \mathbin{\underline{\otimes}} 1_y = D(x \cdot e_i \cdot y)$ になります。上下の層は両側に同じ係数を与えます。
:::

::: corollary cor:strd-complete (この動きはすべての一般方程式を見つけます)
$d$ と $e$ を $\Sigma$ 上の並列図とします。各厳密なモノイド カテゴリの $\Sigma$ の各割り当てに対して同じ値がある場合は、$d \sim e$ になります。
:::

::: proof
カテゴリ $\mathcal{D}(\Sigma)$ は、@thm:strd-free によって厳密です。割り当て $X_a = a$ と $X_f = f$ を取り込みます。 $\mathcal{D}(\Sigma)$ の恒等関手は厳密なモノイドであり、$a$ を $X_a$ に送信し、$f$ を $X_f$ に送信します。 @thm:strd-freeの一意性により値を与えるので、$d$の値は$d$のクラスになります。等しい値は等しいクラスを意味し、これは $d \sim e$ です。
:::

ここでは 1 つのカテゴリでは十分ではないかもしれません。 $\mathsf{Set}$ と $\times$ では、$a \to ()$ の 2 つのボックスは同じ値を持ちますが、2 つの異なるボックスは同等ではありません。

::: check chk:strd-value
1. $i \colon () \to a$ をストランド $a$ の右側に配置し、その後に $m \colon a \, a \to a$ を配置して、画像の括弧付き合成を書き込みます。どのユニットマップが含まれていますか?
2. $f \colon a \to a$ にしましょう。 $f \circ f$ と $f$ が同じ値を持つ割り当てはありますか? $f \circ f \sim f$さんフォローしてますか？
3. @cor:strd-complete の仮説では、なぜ厳密なモノイド カテゴリのみが必要なのでしょうか?
:::
