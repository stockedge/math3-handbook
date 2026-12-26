---
title: 乗算のように動作する製品
---

このセクションでは、ベクトル空間のテンソル積から始めて、結合性があり、自然同型までの単位を持つオブジェクトの積を収集します。

## ベクトル空間のテンソル積

$K$ をフィールドとします。 A2 は、$K$ 上の 2 つのベクトル空間のテンソル積 $V \otimes W$ を構築し、一意の線形同型写像が存在することを @thm:tp-isomorphisms で証明します。
$$ \alpha \colon (U \otimes V) \otimes W \to U \otimes (V \otimes W) , \qquad \lambda \colon K \otimes V \to V , \qquad \sigma \colon V \otimes W \to W \otimes V $$
$\alpha((u \otimes v) \otimes w) = u \otimes (v \otimes w)$、$\lambda(c \otimes v) = c v$、$\sigma(v \otimes w) = w \otimes v$。 A2 によれば、これらはそれぞれ自然な同型写像です。テンソル積は関手 $\otimes \colon \mathsf{Vect}_K \times \mathsf{Vect}_K \to \mathsf{Vect}_K$ で、線形マップ $f \colon V \to V'$ と $g \colon W \to W'$ のペアを $(f \otimes g)(v \otimes w) = f(v) \otimes g(w)$ (@prop:tp-map-product) を含むマップ $f \otimes g$ に送信します。したがって、$(U \otimes V) \otimes W$ と $U \otimes (V \otimes W)$ は 2 つの関手 $\mathsf{Vect}_K^3 \to \mathsf{Vect}_K$ であり、$\alpha$ はそれらの間のマップのファミリーであり、スペースのトリプルごとに 1 つずつあります。

ファミリ $\alpha$ は自然な変換 (@def:fnt-natural) です。線形マップ $f \colon U \to U'$、$g \colon V \to V'$、$h \colon W \to W'$ の場合、正方形
$$ \alpha_{U', V', W'} \circ ((f \otimes g) \otimes h) = (f \otimes (g \otimes h)) \circ \alpha_{U, V, W} $$
双方が $(u \otimes v) \otimes w$ を $f(u) \otimes (g(v) \otimes h(w))$ に送信し、これらのベクトルが $(U \otimes V) \otimes W$ にまたがるからです。各 $\alpha_{U, V, W}$ は同型であるため、$\alpha$ は [[自然-同型|自然同型]] (@def:fnt-natural-iso) です。 $c \otimes v$ と $v \otimes w$ について同じ計算を行うと、$\lambda$ と $\sigma$ が自然であることがわかります。

座標では、底をクロネッカー積(@def:tp-kronecker)の順序にすると、$\alpha_{U, V, W}$の行列は単位行列(@sec:mcc-monoidal)になります。スワップ $\sigma$ には順列行列がありますが、両方の空間の次元が少なくとも $2$ である場合、これは単位行列ではありません。

## さらに 3 つの製品

他のカテゴリでも同じパターンが表示されます。

1. *セット。* $\mathsf{Set}$ では、マップ $((a, b), c) \mapsto (a, (b, c))$ は全単射 $(A \times B) \times C \to A \times (B \times C)$ です。ワンポイントセット $1 = \{\ast\}$ の場合、マップ $(\ast, a) \mapsto a$ は全単射 $1 \times A \to A$ です。これらの全単射は、純粋なテンソルの代わりに要素を使用した上記の計算により自然なものです。プロダクト トポロジでは、同じマップが $\mathsf{Top}$ の同相写像です。
2. *直接和。* $\mathsf{Vect}_K$ では、直接和 $V \oplus W$ も自然同型 $((u, v), w) \mapsto (u, (v, w))$ まで結合し、ゼロ空間が単位になります。これは $\mathsf{Vect}_K$ (@ex:lim-products) の積ですが、$\dim (V \otimes W) = \dim V \cdot \dim W$ 以降はテンソル積ではありません。
3. *エンド関手* $\mathcal{C}$ をカテゴリとします。関手 $\mathcal{C} \to \mathcal{C}$ は関手 カテゴリ $[\mathcal{C}, \mathcal{C}]$ (@def:fnt-functor-category) を形成します。合成は、単位として恒等関手 $1_{\mathcal{C}}$ を使用したオブジェクト上の積です。ここで、$(H \circ G) \circ F = H \circ (G \circ F)$ と $1_{\mathcal{C}} \circ F = F$ は方程式として成立し、同型写像は必要ありません。合成は、@def:fnt-horizontal の水平合成によって、$[\mathcal{C}, \mathcal{C}]$ の射にも作用します。

他の 3 つのケースとは異なり、エンド関手には一般に自然同型 $G \circ F \cong F \circ G$ がありません。 $\mathsf{Set}$ 上の関手 $F(X) = X \times X$ および $G(X) = X + X$ の場合、2 点セットにより $|G(F(X))| = 8$ および $|F(G(X))| = 16$ が得られます。したがって、モノイド カテゴリはスワップを要求せず、@sec:mcc-braided はそれをさらなる構造として追加します。

## なぜ方程式ではなく同型写像なのか

$\mathsf{Set}$ では、多くのテキストと同様に、$(A \times B) \times C$ を $A \times (B \times C)$ と識別できます。ただし、2 つのセットは異なり、それらを識別する計算では各ステップで全単射 $\alpha$ が使用されます。モノイド カテゴリは $\alpha$ をデータとして記録し、それが自然であることを要求し、4 つの要素を括弧で括り直す 2 つの方法が一致することを要求します。 @sec:mcc-coherence のコヒーレンス定理により、この識別が正当化されます。

::: check chk:mcc-opening
1. $\lambda \colon K \otimes V \to V$ が $V$ で自然であることを示します。
2. 基底$e_1 \otimes e_1, e_1 \otimes e_2, e_2 \otimes e_1, e_2 \otimes e_2$にスワップ$\sigma \colon K^2 \otimes K^2 \to K^2 \otimes K^2$の行列を書きます。
3. $G \circ F \not\cong F \circ G$ で上記以外の 2 つの関手 $F, G \colon \mathsf{Set} \to \mathsf{Set}$ を求めます。
:::
