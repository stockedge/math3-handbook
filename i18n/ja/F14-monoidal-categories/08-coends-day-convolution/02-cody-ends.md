---
title: 境界としての終点と共終点
---

ボックス上の積分は、一度に 1 つの変数ずつ計算できます。端と端にはそのような規則がありますか?

## 定義と存在

$T \colon \mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathcal{E}$ を関数とします。 @def:kan-coend により、$e$ から $T$ までのウェッジは $w_c \colon e \to T(c, c)$ ファミリーになります。
$$ T(c, f) \circ w_c = T(f, c') \circ w_{c'} \colon e \to T(c, c') \qquad \text{for each } f \colon c \to c' . $$ {#eq:cody-ウェッジ}
最後の $\int_c T(c, c)$ はユニバーサル ウェッジです。各ウェッジは正確に 1 つの方法 (@fig:cody-wedge) で因数分解されます。 [[coend]] $\int^c T(c, c)$ はユニバーサル カウエッジです。 $T$ の coend は、$\mathcal{E}^{\mathrm{op}}$ の値を持つ $T^{\mathrm{op}}$ の end であるため、end に関する各ステートメントには coend の二重性があります。

::: figure fig:cody-wedge {fig=f14-cody-wedge width=0.8}
関手 $T$ のユニバーサル ウェッジ。内側の四角は終了の条件 @eq:cody-wedge です。 2 番目のウェッジ $v$ では、ちょうど 1 つの破線矢印 $u$ により、三角形がすべてのオブジェクト $c$ に対して交換されます。
:::

::: proposition prop:cody-existence (イコライザーとして終了)
$\mathcal{C}$ を小さくし、$\mathcal{E}$ に積とイコライザーを持たせます。次に、各 $T \colon \mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathcal{E}$ には終端、つまり 2 つの射のイコライザーがあります。
$$ \prod_{c} T(c, c) \rightrightarrows \prod_{f \colon c \to c'} T(c, c') . $$ {#eq:コーディイコライザー}
関手は積を保持し、イコライザーは端を保持します。二重に、$\mathcal{E}$ に余積と余等化器があり、余剰を維持する関手によって余剰が存在する場合、余剰が存在します。
:::

::: proof
$f$ では、2 つの射はコンポーネント $T(c, f) \circ \operatorname{pr}_c$ および $T(f, c') \circ \operatorname{pr}_{c'}$ を持ちます。 @eq:cody-wedge が成立する場合、$e$ のファミリー $(w_c)$ はそれらを正確に等しくします。したがって、ユニバーサル ウェッジはイコライザー (@def:lim-equalizer) と同じであり、積を保持する関手とイコライザーがそれを保持します。
:::

セットの場合、$S \times -$ などの左随伴はコリミット (@prop:adj-exponential、@thm:adj-preserves-limits) を維持します。それで
$$ S \times \int^c T(c, c) \cong \int^c S \times T(c, c) . $$ {#eq:cody-product-rule}

## エンドへの変形、およびコエンドからの変形

::: proposition prop:cody-hom (ホームとエンド)
$\mathcal{E}$ を局所的に小さいものとし、$T \colon \mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathcal{E}$ を関手、$X$ を $\mathcal{E}$ のオブジェクトとする。 $T$ の終端または終端が存在する場合、
$$ \mathcal{E} \Bigl( X, \int_c T(c, c) \Bigr) \cong \int_c \mathcal{E}(X, T(c, c)) , \qquad \mathcal{E} \Bigl( \int^c T(c, c), X \Bigr) \cong \int_c \mathcal{E}(T(c, c), X) , $$ {#eq:cody-hom}
$X$ では両方の全単射が自然です。
:::

::: proof
$\mathsf{Set}$ の $(c', c) \mapsto \mathcal{E}(X, T(c', c))$ の末尾は、$(w_c)$ と @eq:cody-wedge のセットです。したがって、$X$ から $T$ までのウェッジのセットになります。普遍的な性質により、$u \mapsto (w_c \circ u)_c$ は $\mathcal{E}(X, \int_c T(c, c))$ からこのセットへの全単射です。したがって、$\mathcal{C}$ が大きい場合にも、ファミリはセットを形成します。 $X$ では全単射が自然です。 2 番目のステートメントは、$\mathcal{E}^{\mathrm{op}}$ の最初のステートメントです。最後の関手は $(c', c) \mapsto \mathcal{E}(T(c, c'), X)$ です。
:::

## パラメータとフビニの定理

::: theorem thm:cody-fubini (パラメータとフビニ)
1. $T \colon \mathcal{A}^{\mathrm{op}} \times \mathcal{A} \times \mathcal{D} \to \mathcal{E}$ を関手とし、すべての端 $S(d) = \int_a T(a, a, d)$ が存在し、くさび $w^d$ があると仮定します。次に、各 $w_a^d \colon S(d) \to T(a, a, d)$ が $d$ で自然になるように、$S$ を関手 $\mathcal{D} \to \mathcal{E}$ にする方法が 1 つだけあります。
2. $T \colon \mathcal{A}^{\mathrm{op}} \times \mathcal{A} \times \mathcal{B}^{\mathrm{op}} \times \mathcal{B} \to \mathcal{E}$ を関手とし、すべての $b'$ と $b$ に対して $S(b', b) = \int_a T(a, a, b', b)$ が存在すると仮定します。それから
$$ \int_{(a, b)} T(a, a, b, b) \cong \int_b \int_a T(a, a, b, b) . $$ {#eq:cody-フビニ}
ここでは左端が$\mathcal{A} \times \mathcal{B}$を超えています。一方の側が存在するのは、もう一方の側が存在する場合に限ります。
3. すべての $a'$ および $a$ に対して $\int_b T(a', a, b, b)$ も存在する場合、
$$ \int_a \int_b T(a, a, b, b) \cong \int_b \int_a T(a, a, b, b) , $$ {#eq:cody-interchange}
そしてまた一方の側が存在するのは、もう一方の側が存在する場合にのみ存在します。

二重ステートメントは coend にも当てはまります。
:::

::: proof
*パート 1.* $k \colon d \to d'$ にしましょう。 $T(a, f, d') \circ T(a, a, k) = T(a, a', k) \circ T(a, f, d)$ と同じことが最初の変数にも当てはまるため、ファミリー $T(a, a, k) \circ w_a^d$ は $S(d)$ から $T(-, -, d')$ へのウェッジです。したがって、$S(k)$ は 1 つだけあります。
$$ w_a^{d'} \circ S(k) = T(a, a, k) \circ w_a^d \qquad \text{for all } a . $$ {#eq:cody-パラメータ}
これが$w_a$の自然さです。 $S(d)$ の恒等式は $k = 1_d$ の式を満たし、$S(k') \circ S(k)$ は $k' \circ k$ の式を満たします。したがって、一意性は、$S$ が関手であることを示しています。

*パート 2.* パート 1 によると、$S$ は $\mathcal{B}^{\mathrm{op}} \times \mathcal{B}$ の関手です。そのウェッジを $w_a^{b', b} \colon S(b', b) \to T(a, a, b', b)$ と書きます。各オブジェクト $e$ に対してルールが適用されることを示します。
$$ v_{a, b} = w_a^{b, b} \circ u_b $$ {#eq:cody-fubini-rule}
は、$\mathcal{B}$ 上のウェッジ $u_b \colon e \to S(b, b)$ から $\mathcal{A} \times \mathcal{B}$ 上のウェッジ $v_{a, b} \colon e \to T(a, a, b, b)$ への全単射です。このルールは射 $e' \to e$ による合成で可換であるため、ユニバーサル ウェッジをユニバーサル ウェッジに送信します。

$v$ を $\mathcal{A} \times \mathcal{B}$ 上のくさびとします。固定 $b$ の場合、射 $(f, 1_b)$ は、$(v_{a, b})_a$ が $\mathcal{A}$ 上のくさびであることを示します。したがって、@eq:cody-fubini-rule を持つ $u_b$ は 1 つだけ存在します。 $u$ が $\mathcal{B}$ に対するくさびであることを示します。 $g \colon b \to b'$ の場合、@eq:cody-parameter によって、
$$ w_a^{b, b'} \circ S(b, g) \circ u_b = T(a, a, b, g) \circ w_a^{b, b} \circ u_b = T(a, a, b, g) \circ v_{a, b} , $$
同じように$w_a^{b, b'} \circ S(g, b') \circ u_{b'} = T(a, a, g, b') \circ v_{a, b'}$。 $(1_a, g)$ に対する $v$ のくさび条件により、2 つの右辺は等しくなります。末尾 $S(b, b')$ への射は、すべての $w_a^{b, b'}$ との合成によって決定されます。つまり$S(b, g) \circ u_b = S(g, b') \circ u_{b'}$。

逆に、$u$ を $\mathcal{B}$ 上のウェッジとし、@eq:cody-fubini-rule によって $v$ を定義します。同じ計算を右から左に読むと、$(1_a, g)$ に対する $v$ のウェッジ条件が得られます。 $w^{b, b}$ はウェッジであるため、$(f, 1_b)$ の条件が当てはまります。 $f \colon a \to a'$ と $g \colon b \to b'$ では、次の 2 つを組み合わせます。
$$ \begin{aligned} T(a, f, b, g) \circ v_{a, b} &= T(a, f, b, b') \circ T(a, a, b, g) \circ v_{a, b} = T(a, f, b, b') \circ T(a, a, g, b') \circ v_{a, b'} \\ &= T(a, a', g, b') \circ T(a, f, b', b') \circ v_{a, b'} = T(a, a', g, b') \circ T(f, a', b', b') \circ v_{a', b'} . \end{aligned} $$
最終期は$T(f, a', g, b') \circ v_{a', b'}$です。したがって、$v$ は $\mathcal{A} \times \mathcal{B}$ に対するウェッジです。

*パート 3.* 変数を交換したパート 2 の $T$ と $T$ により、両側は $\int_{(a, b)} T(a, a, b, b)$ になります。
:::

ここでは、カテゴリ $\mathcal{A}$ および $\mathcal{B}$ が大きくなる可能性があります。

::: check chk:cody-ends
1. $\mathcal{C}$ が恒等射のみを持つようにします。 $\int_c T(c, c)$、$\int^c T(c, c)$とは何ですか?
2. $\mathcal{C} = \mathsf{B}G$、$\mathcal{E} = \mathsf{Set}$は@eq:cody-equalizerと書き、末尾をセットで記述します。
3. @thm:cody-fubini のパート 2 では、$S(b, b')$ が $b \neq b'$ の終点でもあるという証明はどこで使用されますか?
:::
