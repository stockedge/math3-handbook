---
title: ファンクターの一貫性
---

$F$ をモノイド関手とし、$X$、$Y$、$Z$ の 3 つのオブジェクトとする。 $F(X) \otimes F(Y) \otimes F(Z)$ から $F(X \otimes Y \otimes Z)$ までのマップはいくつ構築できますか? $X$ と $Y$ を最初に参加することも、$Y$ と $Z$ を最初に参加することもできます。 $\varphi_0$ でユニットを挿入し、再度削除することもできます。これらすべての方法は一致しますか?

## 反復構造マップ

ここでは緩いモノイド関手 $(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ を使用します。 $X_s$ を $s \in S$ の $\mathcal{C}$ のオブジェクトとし、$F X$ を $\mathcal{D}$ のオブジェクト $F(X_s)$ のファミリーとします。単語 $v$ の場合、$\mathcal{C}$ のオブジェクト $v(X)$ と $\mathcal{D}$ のオブジェクト $v(F X)$ があります。 $v = (a \otimes b) \otimes I$ の場合、これらは $(X_a \otimes X_b) \otimes I$ および $(F(X_a) \otimes F(X_b)) \otimes I$ です。 *標準マップ* $\varphi_v \colon v(FX) \to F(v(X))$ は、@thm:mlch-coherence の証明のように再帰によって定義されます。
$$ \varphi_s = 1 , \qquad \varphi_I = \varphi_0 , \qquad \varphi_{v \otimes w} = \varphi_{v(X), w(X)} \circ (\varphi_v \otimes \varphi_w) . $$ {#eq:mlch-standard-map}

他にどのようなマップを構築できますか? $F(X \otimes Y) \otimes (F(Z) \otimes I)$ などの $\mathcal{D}$ のオブジェクトを考えてみましょう。このようなオブジェクトは、文字がすべて異なる単語 $u$ と、$u$ の各文字 $t$ に対応する 1 つの単語 $w_t$ によって与えられます。$t$ の代わりに $F(w_t(X))$ を置きます。これを *混合語* $P$ と呼びます。 $F(w_t(X))$ の代わりに $w_t(FX)$ を使用すると、$F$ のない $S$ という文字の単語、つまり $P$ の *展開* $P^\circ$ が得られます。 $P = F(X \otimes Y) \otimes (F(Z) \otimes I)$ の例では、$(x \otimes y) \otimes (z \otimes I)$ です。 *ステップ* $P \to Q$ は、アイデンティティを使用してテンソル化された次のマップの 1 つです。

- $\mathcal{D}$ のマップ $\alpha$、$\lambda$、または $\rho$、またはその逆。
- 1 つの因子内のマップ $F(g(X))$。$g$ は形式射です。
- マップ $\varphi \colon F(v(X)) \otimes F(w(X)) \to F((v \otimes w)(X))$、またはマップ $\varphi_0 \colon I \to F(I)$。

::: theorem thm:mlch-iterated (モノイドファンクターのコヒーレンス)
$(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ を緩いモノイド関手とし、$X_s$ を $s \in S$ に対する $\mathcal{C}$ のオブジェクトとする。

1. $S$ 上の形式射 $f \colon v \to w$ ごとに、
$$ F(f(X)) \circ \varphi_v = \varphi_w \circ f(FX) . $$ {#eq:mlch-iterated}
2. $v$ と $w$ を同じ単純な単語を持つ単語とし、$c \colon v \to w$ を形式射とします。この場合、$v(FX)$ から $F(w(X))$ までの各ステップの合成は $\varphi_w \circ c(FX)$ と等しくなります。特に、このような 2 つの複合体は等しいです。

$F$ が強い場合、$\varphi$ と $\varphi_0$ の逆をステップとして許可する場合、パート 2 も当てはまります。
:::

::: proof
*パート 1.* 証拠は、身元の場所に $f(FX)$ が入ったクレーム @eq:mlch-claim の証拠です。 $f = \alpha_{u, v, w}$ の場合、方程式は、$(\varphi_u \otimes \varphi_v) \otimes \varphi_w$ で合成された、オブジェクト $u(X)$、$v(X)$、および $w(X)$ の @def:mcc-monoidal-functor の最初の方程式です。ここでは、$\mathcal{D}$ の $\alpha$ の自然性により、3 つのマップ $\varphi_u$、$\varphi_v$、$\varphi_w$ が $\alpha$ を超えています。 $f = \lambda_v$の場合は、
$$ F(\lambda) \circ \varphi_{I \otimes v} = F(\lambda) \circ \varphi_{I, v(X)} \circ (\varphi_0 \otimes 1) \circ (1_I \otimes \varphi_v) = \lambda \circ (1_I \otimes \varphi_v) = \varphi_v \circ \lambda , $$
@def:mcc-monoidal-functor の 2 番目の方程式と $\lambda$ の自然性によって。マップ $\rho_v$ も同様です。 @eq:mlch-iterated が $f$ に当てはまる場合、左側に $F(f(X))^{-1}$、右側に $f(FX)^{-1}$ を合成して、$f^{-1}$ を取得します。ここでは、$\varphi$ の逆は発生しません。複合材料の場合は、2 つの部分のそれぞれに方程式を使用します。 $f \otimes f'$ の場合は、$\varphi$ の自然性と交換則を使用します。

*パート 2.* $u$ と単語 $w_t$ によって与えられる混合単語 $P$ の場合、$\varphi_P \colon P^\circ(FX) \to P$ を $u$ の括弧を使用したマップ $\varphi_{w_t}$ のテンソル積とします。各ステップ $h \colon P \to Q$ に対して、次の形式的な射 $h^\circ \colon P^\circ \to Q^\circ$ があると主張します。
$$ h \circ \varphi_P = \varphi_Q \circ h^\circ(FX) . $$ {#eq:mlch-ステップ}
$\mathcal{D}$ の $\alpha$、$\lambda$、$\rho$ またはその逆のマップの場合、これは自然であり、拡張上では $h^\circ$ と同じマップになります。 $F(g(X))$ の場合は、$h^\circ = g$ のパート 1 です。 $\varphi$ および $\varphi_0$ の場合、それは定義 @eq:mlch-standard-map であり、$h^\circ$ はアイデンティティです。 $h$ が恒等でテンソル化されている場合、$h^\circ$ もテンソル化されています。

プロパティ @eq:mlch-step はコンポジットに渡されます。したがって、$h$ を $P = v(FX)$ から $Q = F(w(X))$ までのステップの複合体とします。ここでは、$\varphi_P = 1$ と $\varphi_Q = \varphi_w$ なので、形式射 $h^\circ \colon v \to w$ を持つ $h = \varphi_w \circ h^\circ(FX)$ になります。 @thm:mlch-coherence というのは $h^\circ = c$ の 1 つだけです。 $F$ が強い場合、すべての $\varphi_P$ は同型であり、@eq:mlch-step とのステップ $h$ は同じ性質の逆関数を持ちます。
:::

すべての括弧が右側にあり、単位がない単語 $v$ の場合、1 つの標準マップが得られます。
$$ F(X_1) \otimes F(X_2) \otimes \dots \otimes F(X_n) \to F(X_1 \otimes X_2 \otimes \dots \otimes X_n) , $$
$n = 0$ の場合は $\varphi_0$ です。自由ベクトル空間関手の場合、$e_{x_1} \otimes \dots \otimes e_{x_n}$ を $e_{(x_1, \dots, x_n)}$ に送信します。緩い関手は、積の $F$ から因子まで、他の方向のマップを提供しません。エプスタインは、対称性 [@epstein1966b] を持つ圏に対するこの種の定理を証明しました。

## 厳密な関手

@thm:mlch-strictification により、モノイダル カテゴリを厳密なカテゴリに置き換えることができます。強いモノイド関手も厳密なものに置き換えることはできますか? $\mathcal{E}(\mathcal{C})$ という構築は役に立ちません。関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、$\mathcal{C}$ のエンド関手を $\mathcal{D}$ のエンド関手に送信しません。オブジェクトが有限シーケンスである別の厳密化を使用します。

::: proposition prop:mlch-strict-functor (関手の厳密化)
$(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ を強力なモノイド関数とします。厳密なモノイド カテゴリ $\mathcal{C}'$ および $\mathcal{D}'$、モノイド同値 $E \colon \mathcal{C} \to \mathcal{C}'$ および $E' \colon \mathcal{D} \to \mathcal{D}'$、およびモノイド関手としての $G \circ E = E' \circ F$ などの厳密なモノイド関手 $G \colon \mathcal{C}' \to \mathcal{D}'$ があります。
:::

::: proof
*圏 $\mathcal{C}'$。 * オブジェクトは、$\mathcal{C}$ のオブジェクトの有限列 $\mathbf{X} = (X_1, \dots, X_n)$ であり、$n \ge 0$ です。すべてのブラケットが右側にある製品を $[\mathbf{X}] = X_1 \otimes (X_2 \otimes (\cdots \otimes X_n))$ とし、$[()] = I$ とします。射ＺＸＱ６ＱＸＺは、ＺＸＱ８ＱＸＺの射ＺＸＱ７ＱＸＺである。積 $\mathbf{X} \otimes \mathbf{Y}$ は、結合されたシーケンス $(X_1, \dots, X_n, Y_1, \dots, Y_m)$ です。 @thm:mlch-coherence によって、形式的同型写像は 1 つだけ存在します。
$$ c_{\mathbf{X}, \mathbf{Y}} \colon [\mathbf{X}] \otimes [\mathbf{Y}] \to [\mathbf{X} \otimes \mathbf{Y}] , $$
ここで、一部のオブジェクトが等しい場合でも、2 つのシーケンスの各場所に 1 つの文字を使用します。射: $f \colon \mathbf{X} \to \mathbf{X}'$ と $g \colon \mathbf{Y} \to \mathbf{Y}'$ については、次のようにします。
$$ f \otimes' g = c_{\mathbf{X}', \mathbf{Y}'} \circ (f \otimes g) \circ c_{\mathbf{X}, \mathbf{Y}}^{-1} . $$ {#eq:mlch-word-product}
$\otimes$ は 1 であるため、これは関手です。オブジェクトの積は厳密に結合され、$()$ は厳密な単位です。

射 $f$、$g$、$h$ については、$(f \otimes' g) \otimes' h$ と $f \otimes' (g \otimes' h)$ を比較します。 @eq:mlch-word-product の最初のマップは $d' \circ ((f \otimes g) \otimes h) \circ d^{-1}$ です。$d \colon ([\mathbf{X}] \otimes [\mathbf{Y}]) \otimes [\mathbf{Z}] \to [\mathbf{X} \otimes \mathbf{Y} \otimes \mathbf{Z}]$ は正式で、$d'$ はターゲットの同じマップです。 2 番目は、他のブラケットからの正式なマップ $e$ および $e'$ を含む $e' \circ (f \otimes (g \otimes h)) \circ e^{-1}$ です。コヒーレンスでは、$d = e \circ \alpha$ および $d' = e' \circ \alpha$ と表示されます。したがって、$\alpha$ の自然性により、この 2 つは等しいです。 $c_{(), \mathbf{X}} = \lambda$ と $c_{\mathbf{X}, ()} = \rho$ では、$\lambda$ と $\rho$ の自然性により $1_{()} \otimes' f = f = f \otimes' 1_{()}$ が得られます。したがって、$\mathcal{C}'$ は厳密なモノイド カテゴリです。

*関手 $E$。* 1 つのエントリを持つシーケンス $E(X) = (X)$、および $E(f) = f$ とします。 $(X, Y) \to (X \otimes Y)$ と $() \to (I)$ を、$X \otimes Y$ と $I$ の恒等式によって与えられる $\mathcal{C}'$ の射とします。それらは自然な同型写像です。 $E$ に対する @def:mcc-monoidal-functor の方程式では、すべてのマップは、因子ごとに 1 つの文字を持つ単語間の $\mathcal{C}$ の形式射です。したがって、これらの方程式は @cor:mlch-diagrams によって成り立ちます。関手 $E$ は、射の定義により完全かつ忠実です。各 $\mathbf{X}$ は、$[\mathbf{X}]$ の同一性により $E([\mathbf{X}])$ と同型です。したがって、$E$ はモノイド等価です。カテゴリ $\mathcal{D}'$ と関手 $E'$ は、同様に $\mathcal{D}$ から構築されます。

*関手 $G$。* $G(X_1, \dots, X_n) = (F(X_1), \dots, F(X_n))$ とします。 $\varphi_{\mathbf{X}} \colon [F\mathbf{X}] \to F([\mathbf{X}])$ を、すべての括弧が右側にある単語の標準マップ @eq:mlch-standard-map とします。 $F$ が強いので、これは同型写像です。 $f \colon \mathbf{X} \to \mathbf{Y}$の場合は
$$ G(f) = \varphi_{\mathbf{Y}}^{-1} \circ F(f) \circ \varphi_{\mathbf{X}} \colon [F\mathbf{X}] \to [F\mathbf{Y}] . $$
これは関手であり、オブジェクト上では $()$ と積を保持します。射の積については、形式射 $c_{\mathbf{X}, \mathbf{Y}}$ の @thm:mlch-iterated のパート 1 が必要です。
$$ F(c_{\mathbf{X}, \mathbf{Y}}) \circ \varphi_{[\mathbf{X}], [\mathbf{Y}]} \circ (\varphi_{\mathbf{X}} \otimes \varphi_{\mathbf{Y}}) = \varphi_{\mathbf{X} \otimes \mathbf{Y}} \circ c_{F\mathbf{X}, F\mathbf{Y}} . $$
これを、$f$ と $g$ のソースとターゲット、およびそれらの間の $\varphi$ の自然性に使用します。
$$ \begin{aligned} \varphi_{\mathbf{X}' \otimes \mathbf{Y}'} \circ (G(f) \otimes' G(g)) &= \varphi_{\mathbf{X}' \otimes \mathbf{Y}'} \circ c_{F\mathbf{X}', F\mathbf{Y}'} \circ (G(f) \otimes G(g)) \circ c_{F\mathbf{X}, F\mathbf{Y}}^{-1} \\ &= F(c_{\mathbf{X}', \mathbf{Y}'}) \circ \varphi_{[\mathbf{X}'], [\mathbf{Y}']} \circ (F(f) \otimes F(g)) \circ (\varphi_{\mathbf{X}} \otimes \varphi_{\mathbf{Y}}) \circ c_{F\mathbf{X}, F\mathbf{Y}}^{-1} \\ &= F(c_{\mathbf{X}', \mathbf{Y}'}) \circ F(f \otimes g) \circ F(c_{\mathbf{X}, \mathbf{Y}})^{-1} \circ \varphi_{\mathbf{X} \otimes \mathbf{Y}} = F(f \otimes' g) \circ \varphi_{\mathbf{X} \otimes \mathbf{Y}} . \end{aligned} $$
したがって、$G(f) \otimes' G(g) = G(f \otimes' g)$ および $G$ は厳密なモノイド関手です。

*正方形。* オブジェクト $G(E(X)) = (F(X)) = E'(F(X))$ 上。 1 つのエントリを持つシーケンスの場合、標準マップは ID であるため、$G(E(f)) = F(f) = E'(F(f))$ になります。 @prop:mnct-compose により、$G \circ E$ の構造は、射 $(X, Y) \to (X \otimes Y)$ として、$X \otimes Y$ の恒等式に $G$ が適用されます。 $1^{-1} \circ F(1) \circ \varphi_{X, Y} = \varphi_{X, Y}$です。 $E' \circ F$ の構造も $\varphi_{X, Y}$ です。ユニットは両方とも$\varphi_0$です。
:::

正方形を四周する 2 つの方法は等しいだけでなく、同形です。価格は大きなカテゴリです。シーケンス $(X, Y)$ はシーケンス $(X \otimes Y)$ と同型ですが、等しくはありません。

::: check chk:mlch-functors
1. $F$は緩めにしましょう。 $F(X) \otimes F(Y)$ から $F(X \otimes Y)$ までのステップの 2 つの複合を記述します。1 つは $\varphi$ のみで、もう 1 つは因子の間に単位を挿入します。
2. $F$ をモノイド関手とみなされるモノイドの準同型とします。モノイド $M$ の $\mathcal{C}'$ とは何ですか? $G$ とは何ですか?
:::
