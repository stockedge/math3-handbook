---
title: 画像間の方程式
---

モノイド オブジェクト $M$ には、積 $m \colon M \otimes M \to M$ と単位 $i \colon I \to M$ (@def:mcc-monoid-object) があります。写真では、$m$ は 2 本のストランドが結合する点、$i$ はストランドが始まる点です。結合法則では、葉が 3 枚ある 2 本の木は等しいとされています。この移動によってどのストランドが最初に結合するかを変更することはできないため、原則としてこの規則を追加します。移動とそのようなルールを合わせてどのように計算しますか?

## ルールを含む図

$R$ を、$\Sigma$ 上の並列図のペア $(d_i, e_i)$ のセットとする。 @cor:strd-sound のように有限ステップで $d$ から $d'$ に到達する場合は、$d \sim_R d'$ と書きます。

::: proposition prop:strd-presentation (ボックスと方程式)
$\Sigma$ をモノイダル署名、$R$ を並列図のペアのセットとする。

1. $S$ 上の単語と $\sim_R$ 下のダイアグラムのクラスは、$\mathcal{D}(\Sigma)$ の演算を伴う厳密なモノイド カテゴリ $\mathcal{D}(\Sigma \mid R)$ を形成します。
2. $\mathcal{C}$ を厳密なモノイド カテゴリとし、$X$ を $R$ の各ペアに対する $\Sigma$ と $d_i(X) = e_i(X)$ の割り当てとします。次に、各文字 $a$ を $X_a$ に送信し、各ボックス $f$ を $X_f$ に送信する厳密なモノイド 関手 $\mathcal{D}(\Sigma \mid R) \to \mathcal{C}$ が 1 つだけ存在します。このようにして、各厳密モノイド関手 $\mathcal{D}(\Sigma \mid R) \to \mathcal{C}$ が生じます。
:::

::: proof
$d \sim_R d'$ にしましょう。次に、ステップでは上下のレイヤーを許可するため、図 $e$ および $h$ に $e \circ d \sim_R e \circ d'$ および $d \circ h \sim_R d' \circ h$ が適合します。また、$x \cdot d \cdot y \sim_R x \cdot d' \cdot y$: $x' \cdot d_i \cdot y'$ の置換は $x \, x' \cdot d_i \cdot y' \, y$ の 1 つになり、移動の場合は @thm:strd-free の証明にあります。したがって、$\circ$ と $\otimes$ は、$\sim_R$ の下のクラスで定義されます。公理は $\mathcal{D}(\Sigma)$ で成り立ち、$\sim_R$ には $\sim$ が含まれるため、より大きなクラスでも成り立ちます。これはパート 1 を証明します。

パート 2 では、$D \colon \mathcal{D}(\Sigma) \to \mathcal{C}$ を $X$ に対する @thm:strd-free の関数とします。 @cor:strd-sound では、$d \sim_R d'$ の場合、$d$ と $d'$ で同じ値になります。したがって、$\mathcal{D}(\Sigma \mid R)$ の関手を定義します。$D$ がそうであるため、この関手は厳密なモノイドです。 $Q \colon \mathcal{D}(\Sigma) \to \mathcal{D}(\Sigma \mid R)$ を、ダイアグラムをそのクラスに送信する厳密な関手とします。クレームにある 2 つの関数は、@thm:strd-free による $Q$ との合成後に一致します。 $Q$ は射に関して全射なので、それらは等しいです。逆に、$E \colon \mathcal{D}(\Sigma \mid R) \to \mathcal{C}$ を厳密なモノイドとします。次に、$E \circ Q$ は、割り当て $X_a = E(a)$、$X_f = E(f)$、および $d_i(X) = E(Q(d_i)) = E(Q(e_i)) = e_i(X)$ から得られます。
:::

::: example ex:strd-monoid (モノイドの法則)
$\Sigma$ を $m \colon a \, a \to a$ と $i \colon () \to a$ を持つモノイドの署名とします。 $R$ に 3 つの方程式があるとします。
$$ m \circ (m \otimes 1) = m \circ (1 \otimes m) , \qquad m \circ (i \otimes 1) = 1_a , \qquad m \circ (1 \otimes i) = 1_a . $$
@prop:strd-presentation により、$\mathcal{D}(\Sigma \mid R)$ から厳密なモノイダル圏 $\mathcal{C}$ への厳密なモノイド関手は、$\mathcal{C}$ のモノイド オブジェクトと同じになります。したがって、これらの図で一度証明した方程式は、すべてのモノイドオブジェクトに当てはまります。
:::

## スカラー

第 1 章では、エックマン-ヒルトンの議論を使用して、$\operatorname{End}(I)$ (@cor:mnct-scalars) の $s \circ t = t \circ s$ を証明しました。 @fig:strd-scalars では、2 つのボックスが相互に動きます。

::: figure fig:strd-scalars {fig=f14-strd-scalars width=0.95}
2 人のスカラーが通勤します。ボックス $s$ は $t$ の左側にあります。最初の写真は$t \circ s$、最後の写真は$s \circ t$です。その間には、$s$ と $t$ が並んでおり、最初は $s$ が高く、次に同じ高さになり、次に $t$ が高くなります。
:::

すべての単語が空であるため、レイヤーのリストは 2 つだけです。 $u = v = w = ()$とは一手違います。

::: pitfall pit:strd-scalar (スカラーはストランドを通過しません)
ストランド $a$ の左側にあるスカラー $s$ はレイヤー $((), s, a)$ で、右側は $(a, s, ())$ です。 1 つのレイヤーを持つ図には移動がないため、ある層から別の層に移動することはありません。 @prop:mnct-two-actions によって、2 つの値が異なるモノイド カテゴリが存在します。$\overline{\mathbb{C}}$ の左側の数値 $i$ は $i$ の乗算を与え、右側の数値は $-i$ の乗算を与えます。 $\mathsf{Vect}_K$ では 2 つの値は等しいですが、これは $R$ では追加のルールです。
:::

## 製品と感想

ルール $(g \otimes k) \circ (f \otimes h) = (g \circ f) \otimes (k \circ h)$ はどのようになりますか?左側は $f, h, g, k$ として画像を行ごとに読み取り、右側は $f, g, h, k$ として列ごとに読み取ります。これらのリストは、$h$ と $g$ の 1 つの手が異なりますが、状況は同じです。

縦線や横線にも絵を映すことができます。鏡像の場合、すべての単語を反転し、各レイヤーで左右を入れ替えます。逆さまの画像の場合、各ボックスのソースとターゲットを交換し、レイヤーの順序を逆にします。どちらの反射も、@eq:strd-move の 2 つのペアを同じ種類の 2 つのペアに送信します。したがって、$d \sim_R d'$ の場合、反射された図は反射ルールによって関連付けられ、1 つの証明で 4 つが得られます。画像、その鏡像、逆さまの画像、および半回転した画像です。

モノイドのルールの鏡像は、同じルールのセットです。逆さまにすると、ボックス $a \to a \, a$ とボックス $a \to ()$ のルールになります。これらは第 4 章のコモノイドオブジェクトです。

::: check chk:strd-calculus
1. @ex:strd-monoidの3つのルールを絵で描きます。ユニットルールの右側の絵はどれですか?
2. ボックス $z \colon a \to a$ は $z \circ z = z$ を満たします。このルールに基づいて $(z \otimes z) \circ (z \otimes 1)$ を簡略化します。
3. 「$a$ の左側にあるスカラー」の 4 つの写真のうち、$a$ の右側にスカラーがあるものはどれですか?
:::
