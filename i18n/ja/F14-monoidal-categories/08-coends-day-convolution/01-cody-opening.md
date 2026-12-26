---
title: アクションに沿って接着する
---

$G = \{1, g\}$ を 2 つの要素を持つグループとする。これはセット $X = \{1, 2, 3\}$ に対して右から作用し、$g$ が $1$ と $2$ を交換し、$3$ を修正します。左から $Y = \{a, b\}$ に作用し、$g$ が $a$ と $b$ を交換します。 $G$ がある因数から別の因数に受け渡せるように、$X$ と $Y$ を乗算するにはどうすればよいでしょうか?

## 6ペアと3クラス

$X \times Y$ セットには 6 ペアあります。私たちは識別します
$$ (x h, y) \sim (x, h y) \qquad \text{for } h \in G . $$ {#eq:cody-gluing}
$h = g$、$x = 1$、$y = b$ の場合、$1 g = 2$ と $g b = a$ なので、$(2, b) \sim (1, a)$ となります。同じく$(2, a) \sim (1, b)$。 $x = 3$ の場合は、$3 g = 3$ であるため、$(3, a) \sim (3, b)$ になります。残り 3 つのクラス (@fig:cody-gluing)。

::: figure fig:cody-gluing {fig=f14-cody-gluing width=0.8}
3点セットと2点セットの6足 $(x, y)$。 $g$ のアクションが識別する 2 つのペアを線で結びます。数字はクラスをカウントします。
:::

商はF6(@sec:kan-coends)の設定$X \times_G Y$となります。そこから $Z$ へのマップは、$v(xh, y) = v(x, hy)$ を持つマップ $v \colon X \times Y \to Z$ と同じです。リング $R$ 上の右側のモジュール $M$ と左側のモジュール $N$ の場合、テンソル積 $M \otimes_R N$ は、$m r \otimes n = m \otimes r n$ (@def:tnsm-tensor-product、@thm:tnsm-universal) を持つ普遍アーベル群です。

## アクションとしての関手

左側の $G$ セットは関手 $\mathsf{B}G \to \mathsf{Set}$ であり、右側の $G$ セットは関手 $\mathsf{B}G^{\mathrm{op}} \to \mathsf{Set}$ です。ここで、$\mathsf{B}G$ を任意の小カテゴリ $\mathcal{C}$ に置き換えます。関手 $F \colon \mathcal{C} \to \mathsf{Set}$ をアクションとして扱います。 $f \colon c \to c'$ および $x \in F(c)$ の場合は、$f x = F(f)(x) \in F(c')$ と書きます。次に$1 x = x$と$(g f) x = g (f x)$。プレシーフ $W \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ および $w \in W(c')$ の場合は、$w f = W(f)(w) \in W(c)$ と書きます。次に$w 1 = w$と$w (g f) = (w g) f$。この章全体でこれら 2 つの表記を維持します。

$W$ と $F$ を接着するには、同じオブジェクト $c$ に対して、$(w, x)$ と $w \in W(c)$ および $x \in F(c)$ のすべてのペアを取得し、識別します。
$$ (w f, x) \sim (w, f x) \qquad \text{for } f \colon c \to c' , \; w \in W(c') , \; x \in F(c) . $$ {#eq:cody-functor-gluing}
最初のペアは $c$ に存在し、2 番目のペアは $c'$ に存在します。このセットは、@eq:kan-coend-formula のように coend です。このような商の計算を容易にするのはどのルールですか?そして、$\mathcal{C}$に製品$\otimes$がある場合、何を接着できますか?

::: check chk:cody-opening
1. $g$ が $Y = \{a, b\}$ の両方の点を修正し、$G$ が上記のように $X = \{1, 2, 3\}$ に作用するようにします。 $X \times Y$ にはクラスがいくつありますか?
2. 左乗算で $Y = G$ とします。 $X \times G$ の各クラスに $(x, 1)$ のペアが 1 つだけ含まれていることを示します。
3. $\mathcal{C}$ が恒等射しか持たない場合、@eq:cody-functor-gluing はどの要素を識別しますか?
:::
