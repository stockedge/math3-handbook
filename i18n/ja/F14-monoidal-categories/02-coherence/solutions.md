---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:mlch-opening
1. $b$、$c$、$d$ を $\alpha_{b, c, d}$ で移動し、左から $a$ を掛け、右から $e$ を掛けます。
2. 一歩進めば$a(b(c(de)))$へ。 $((ab)c)(de)$ と $(ab)((cd)e)$ からの 2 つのステップがそれにつながります。
:::

::: answer chk:mlch-formal
1. 普通の単語は $a, b, a$ で、通常の形式は $a \otimes (b \otimes a)$ です。
2. $a$、$I \otimes a$、$a \otimes I$という単語。
3. いいえ。形式的な式のすべての部分は平文のままであり、$a, b$ と $b, a$ は異なるシーケンスです。
4. いいえ。ソースの単語は $(x \otimes x) \otimes x$ で、ターゲットの単語は $x \otimes (x \otimes x)$ です。矢印 $1_X$ は、これら 2 つの単語間の形式射の値ではありません。
:::

::: answer chk:mlch-cayley
1. 固定文字列 $w = f(\text{empty string})$ を先頭に書き込む $f(y) = wy$ マップ。
2. $A$、$X$、$Y$、$Z$の五角形。
3. 複合$A \otimes (B \otimes -) = (A \otimes B) \otimes -$と$\gamma = 1$。
:::

::: answer chk:mlch-strictification
1. ステップ 2 の $\Lambda(\rho_A)$ の方程式について。私たちが使用するケリーの定理の 2 つの方程式もそれに依存します。
2. $\varphi$ と $\varphi_0$ は単位であるため、これは厳密関手です。一般に、それは圏の同型ではありません。各 $n$ に対して、$\mathrm{Mat}_K$ と可逆行列 $n \times n$ 行列 $P_n$ を考えます。関手 $F(n) = n$、$F(A) = P_n A P_m^{-1}$ と $\gamma_{m, n} = P_{mn}(P_m^{-1} \otimes 1)$ はモジュールのエンド関手です。 $F$ が恒等関手でない場合、$\Lambda(1)$ と同型ですが、どの $\Lambda(k)$ とも等しくありません。
3. モノイド $M$ は、$a \mapsto L_a$ によるマップ $f \colon M \to M$ と $f(xy) = f(x)y$ のモノイドと同型です。
:::

::: answer chk:mlch-coherence
1. 忠実度は最後のステップで使用され、$\Lambda(f) = \Lambda(g)$ から $f = g$ に移行します。 $N(v)$ には括弧のない厳密性が使用されるため、$N(v) = N(w)$ となります。これは特許請求の範囲でも再度使用されており、$\mathcal{D}$ の構造マップが同一性です。
2. はい、両方とも形式射 $I \otimes I \to I$ です。コヒーレンス定理の証明では、@thm:mnct-kelly の最初の 2 つの方程式のみが使用されるため、そこから 3 番目の方程式を推定できます。最初の 2 つの方程式は事前に証明する必要があります。
3. $a \otimes b$ および $c \otimes d$ の場合、マップ $n$ はアイデンティティです。つまり$n_v = j_{(a, b), (c, d)} = (1 \otimes j_{b, (c, d)}) \circ \alpha_{a, b, c \otimes d} = \alpha_{a, b, c \otimes d}$。
:::

::: answer chk:mlch-limits
1. 証明には、$N \times N = N$ と複数のマップ $N \to N$ を持つオブジェクトが必要です。有限セットの場合、これにより、$N$ は最大でも 1 つの要素を持つことになり、マップは 1 つだけになります。
2. $5$ という数字は、$6 = 2 \cdot 3$ 以降、$(1, 1)$ を表します。マップはこれを $(2, 2)$、番号 $4 \cdot 5 - 1 = 19$ に送信します。
3. 厳密性により、アソシエーターなしで $\beta$ の方程式が得られます。スケルタリティは $D_a \otimes D_b = D_{a + b}$ を与えるため、$\mu_{a, b}$ は自己同型であり、スカラー $\beta(a, b)$ を持ちます。
:::

::: answer chk:mlch-functors
1. 1 つは $\varphi_{X, Y}$ です。もう1つは$F(\rho_X \otimes 1_Y) \circ \varphi_{X \otimes I, Y} \circ (\varphi_{X, I} \otimes 1) \circ ((1 \otimes \varphi_0) \otimes 1) \circ (\rho^{-1}_{F(X)} \otimes 1)$です。それらは、@def:mcc-monoidal-functor の 3 番目の式と $\varphi$ の自然性によって等しくなります。
2. $\mathcal{C}'$ のオブジェクトは、$M$ の要素の有限シーケンスです。 $M$ に同じ積がある場合、2 つのシーケンス間に射は 1 つありますが、それ以外の場合は射はありません。関手 $G$ は各エントリに準同型を適用します。
:::

::: answer chk:mlch-rewriting
1. $(ab)((cd)e)$ のメジャーは $2 + 1 + 2 + 1 = 6$ で、最後のワードのメジャーは $4$ です。したがって、最大でも 2 つのステップがあります。 $ab$ の場合と $(cd)e$ の場合の 2 つのステップが可能であり、両方が必要です。したがって、各ルートには 2 つのステップがあります。
2. 結果は、$((ab)c)(de)$、$((ab)(cd))e$、および $((a(bc))d)e$ です。 1 つ目と 2 つ目は、ブロック $ab$、$c$、$d$、$e$ で五角形を開始します。 2 番目と 3 番目は、$a$、$b$、$c$、$d$ のブロックで五角形を開始します。 3 番目のステップは最初のステップのブロック $(ab)c$ 内で発生するため、1 番目と 3 番目は正方形を開始します。
3. いいえ、両側は同じ単語間の形式射ではなく、一般に方程式は偽です。
:::

## 演習

::: solution exr:mlch-words
プレーンワードは、$a, b, c, b$、$a, a$、および空のシーケンスです。通常の形式は、$a \otimes (b \otimes (c \otimes b))$、$a \otimes a$、および $I$ です。単純な単語は異なるため、リストの 2 つの異なる単語の間に正式な射はありません。
:::

::: solution exr:mlch-which-formal
1. どちらも $I \otimes (I \otimes a)$ から $I \otimes a$ までの正式な単語です。したがって、それらは平等です。
2. 交換マップは正式なものではなく、$e_1 \otimes e_2$ では 2 つのマップが異なります。
3. $f$ は任意の射であるため、これらは正式なものではありません。 $\alpha$ の自然性により、それらは等しいです。
4. 1つ目は形式的なものです。 2 番目は $\mathcal{F}(S)$ の合成値ではありません。最初の要素のターゲット単語は $t \otimes (t \otimes t)$ で、2 番目の要素のソース単語は $(t \otimes t) \otimes t$ です。 $\alpha_{T, T, T}$ は反転可能なため、これらは $\alpha_{T, T, T} = 1$ の場合にのみ等しくなります。 @sec:mlch-limits の最初の例では、$-1$ です。
:::

::: solution exr:mlch-four
メジャーを含む単語は、$((ab)c)d$ と $3 + 2 + 1 = 6$、$(a(bc))d$ と $3 + 1 + 1 = 5$、$(ab)(cd)$ と $2 + 1 + 1 = 4$、$a((bc)d)$ と $1 + 2 + 1 = 4$、および $a(b(cd))$ と $3$ です。手順は次のとおりです
$$ ((ab)c)d \to (a(bc))d \to a((bc)d) \to a(b(cd)) , \qquad ((ab)c)d \to (ab)(cd) \to a(b(cd)) . $$
これらは $3$ および $2$ ステップを持つ 2 つのルートであり、他のステップは存在しません。これが五角形です。
:::

::: solution exr:mlch-strict-pentagon
1. 両方の図のすべてのマップは ID であるため、どちらも $1 = 1$ となります。
2. $M$ は可換であるため、自然性はすべての $a$、$l$、および $r$ に当てはまります。五角形の一方の側には 2 つのアソシエーターがあり、もう一方の側には 3 つのアソシエーターがあります。係数 $1 \otimes a$ は $1 \cdot a = a$ です。したがって、$a^2 = a^3$ と表示され、$a$ は反転可能なため、$a = 1$ になります。三角形には $l a = r$ と書かれているので、$l = r$ になります。答えは、$a = 1$ と $l = r$ で、$l$ には反転可能な要素が必要です。
:::

::: solution exr:mlch-group-cayley
1. 関手 $G \to G$ は集合 $G$ の写像 $f$ です。同型 $\gamma$ は恒等式なので、$f(xy) = f(x) y$ です。すべての射は恒等であるため、2 つの規則が成り立ちます。 @eq:mlch-equivariant とその後のテキストにより、オブジェクトはマップ $L_a$ になります。自然変換は値として恒等性を持っているので、射は恒等性だけです。
2. 関手 $\Lambda$ は $a$ を $L_a$ に送信します。これは恒等射のみによる 2 つのカテゴリ間の等価性であるため、オブジェクトに対する全単射となります。製品と本体を保管します。したがって、$G$ はマップ $L_a$ のモノイドと同型です。
3. $L_a \circ L_{a^{-1}} = L_1 = 1$ なので、各 $L_a$ はセット $G$ の順列になります。逆数を使用するのはここだけです。モノイドの場合、マップ $L_a$ は全単射である必要はありません。
:::

::: solution exr:mlch-loops
1. 恒等式 $1_v$ は形式射 $v \to v$ です。 @thm:mlch-coherence $f = 1_v$ なので、$f(X) = 1$。
2. パート 1 では、唯一の形式射 $a \otimes a \to a \otimes a$ が値として恒等性を持ちます。 $V$ の $u \neq 0$ を取得します。次に、$u \otimes u \neq 0$と$c \neq 1$なので、$c (u \otimes u) \neq u \otimes u$です。
3. マップ $(x \otimes y) \otimes z \mapsto x \otimes (y \otimes z)$ および $(x \otimes y) \otimes z \mapsto z \otimes (y \otimes x)$。 $V$ に少なくとも $2$ および $W \neq 0$ のディメンションがある場合は異なります。 1つ目はアソシエーターなので形式的です。形式射 $(a \otimes b) \otimes a \to a \otimes (b \otimes a)$ が 1 つしかないため、2 番目はそうではありません。 2 つの文字 $a$ は同じ値 $V$ を持ち、2 番目のマップはそれらを交換します。
:::

::: solution exr:mlch-free-monoid
1. 形式射 $v \to w$ は、$\bar v = \bar w$ の場合にのみ存在し、関手はそれを $\bar v$ の恒等式に送信します。 $\overline{v \otimes w} = \bar v \, \bar w$ と $\bar I = ()$ があるため、関手は厳密です。それは @thm:mlch-coherence によって完全かつ忠実です。$\bar v = \bar w$ の場合は射 $v \to w$ が 1 つだけあり、それ以外の場合はまったくありません。 $p$ は $r(p)$ の単純な単語であるため、オブジェクトに関しては全射法です。したがって等価です。
2. 同型写像 $r(p) \otimes r(q) \to r(p \, q)$ が必要で、形式的な選択肢は @thm:mlch-coherence の証明の写像 $j_{p, q}$ だけです。ユニットには$1 \colon I \to r(())$を使用してください。 3 つの方程式は形式射間の方程式なので成立します。関手は厳密ではありません。$r(a, b) \otimes r(c) = (a \otimes b) \otimes c$ は $r(a, b, c)$ という単語ではありません。
3. 等価性は完全かつ忠実です。 $\bar v$ と $\bar w$ の間には、等しい場合には射が 1 つあり、そうでない場合は射がありません。したがって、$v$ と $w$ にも同じことが当てはまります。それぞれの形式的な射と同様に、射は同型です。
:::

::: solution exr:mlch-invertible
1. 骨格圏では、同型オブジェクトは同等です。したがって、$A \otimes B = I = B \otimes A$ を持つ $B$ がある場合、$A$ はまさに反転可能です。 $A$ と $A'$ が $B$ と $B'$ で反転可能な場合は、$(A \otimes A') \otimes (B' \otimes B) = I$ となり、他の順序でも同じことが当てはまります。カテゴリが厳密であるため、製品は関連付けられており、$I$ はユニットです。 $A$ の逆は $B$ です。それで私たちにはグループがあります。
2. @prop:mlch-skeletal の証明は小さな変更で機能します。 $D_a = F(K_a)$ を置き、$\beta(a, b)$ を $D_a \otimes D_b = D_{ab}$ の自己同型 $F(m_{a, b}) \circ \varphi$ のスカラーとします。スカラーは同じ引数によって積を通過します。 $\beta$ の方程式は次のようになります。
$$ \beta(a, bc) \, \beta(b, c) = \omega(a, b, c) \, \beta(ab, c) \, \beta(a, b) , $$
したがって、$\omega$ は $\beta$ の共有境界です。 $K$ の特性や $G$ が可換であるという特性は使用しませんでした。
3. $G$ の要素をオブジェクトとして取得し、$\operatorname{End}(a) = K$ と、$a \neq b$ の唯一の射 $a \to b$ として $0$ を使用します。 $a \otimes b = ab$ とし、$\otimes$ を射 $s \colon a \to a$、$t \colon b \to b$ での $K$ の積とします。要因の 1 つが $0$ の場合、製品は $0$ になります。これは厳密なモノイド カテゴリであり、異なるオブジェクトは同型ではありません。関手 $a \mapsto K_a$ は、$\varphi_{a, b} = m_{a, b}$ および $\varphi_0 = 1$ とともに、$\omega = 1$ であるため、強いモノイドです。それは完全で忠実であり、本質的に客観的です。
:::

::: solution exr:mlch-left-module
1. $y = 1$を入れてください。次に、$f(x) = x f(1)$、つまり $f = R_a$ と $R_a(x) = xa$。 $R_a(R_b(x)) = xba$ があるので、$R_a \circ R_b = R_{ba}$ になります。
2. アソシエータは $(A \otimes^{\mathrm{rev}} B) \otimes^{\mathrm{rev}} C = C \otimes (B \otimes A)$ から $(C \otimes B) \otimes A$ に移行する必要があります。 $\alpha_{C, B, A}^{-1}$ を取得してください。新しいカテゴリの左側のユニット マップは $\rho$、右側は $\lambda$ です。五角形と三角形は$\mathcal{C}$の逆矢印のものです。
3. $\mathcal{C}$ の左側のモジュール エンド関手は、$\mathcal{C}^{\mathrm{rev}}$ のモジュール エンド関手と同じですが、$(Y, X)$ の $\gamma$ の代わりに、$(X, Y)$ の $\gamma$ が使用されます。したがって、@def:mlch-module-endofunctor のルールは次のようになります。
$$ F(\alpha_{X, Y, Z}^{-1}) \circ \gamma_{X, Y \otimes Z} \circ (1_X \otimes \gamma_{Y, Z}) = \gamma_{X \otimes Y, Z} \circ \alpha_{X, Y, F(Z)}^{-1} , \qquad F(\lambda_X) \circ \gamma_{I, X} = \lambda_{F(X)} . $$
$F = - \otimes A$ の場合は、$\gamma_{X, Y} = \alpha_{X, Y, A}^{-1} \colon X \otimes (Y \otimes A) \to (X \otimes Y) \otimes A$ を入力します。これは、$\mathcal{C}^{\mathrm{rev}}$ の @thm:mlch-strictification のステップ 1 です。
4. $\mathcal{C}^{\mathrm{rev}}$ の @thm:mlch-strictification は、$A \mapsto - \otimes A$ の $\mathcal{C}^{\mathrm{rev}}$ と同等です。パート 1 では、同じ順序の変更が示されています。
:::

::: solution exr:mlch-degree
1. $n$ の文字の括弧には $n - 1$ の製品があります。製品の文字の並びをブロックと呼びます。外側の製品以外の製品は、別の製品の左要素または右要素です。 $x \otimes y$ が $(x \otimes y) \otimes z$ の左因子である場合、$x \otimes y$ のブロックを削除し、$y \otimes z$ のブロックを追加するワードからのステップがあります。 $y \otimes z$ が $x \otimes (y \otimes z)$ の正しい要素である場合、単語にステップがあり、単語の先頭に $y \otimes z$ のブロックがありません。したがって、$n - 2$ の内積のそれぞれは 1 つのエッジを与え、単語の各エッジはそれらの 1 つに由来します。もう一方の端の単語には、1 つを除いて指定された単語のすべてのブロックが含まれています。したがって、製品が異なればポイントも異なり、$n - 2$ のエッジが存在します。
2. 各エッジには 2 つの端があります。したがって、$V$ ポイントには $V(n - 2)/2$ エッジがあります。 $n = 5$ の場合は $14 \cdot 3/2 = 21$、$n = 6$ の場合は $42 \cdot 4/2 = 84$、$n = 7$ の場合は $132 \cdot 5/2 = 330$ です。
:::

::: solution exr:mlch-count
結果は表のとおりです。プログラムは、単語からのルートを次の単語までの合計としてカウントし、それぞれの結果を保持します。

|要因 |ポイント |エッジ |ルート |最短 |最長 |
| --- | --- | --- | --- | --- | --- |
| 3 | 2 | 1 | 1 | 1 | 1 |
| 4 | 5 | 5 | 2 | 2 | 3 |
| 5 | 14 | 21 | 9 | 3 | 6 |
| 6 | 42 | 84 | 98 | 4 | 10 |
| 7 | 132 | 330 | 2981 | 5 | 15 |

最後の 2 列は $n - 2$ と $(n - 1)(n - 2)/2$ で、エッジは @exr:mlch-degree と一致します。テスト `TestGraph` は、これらの数値をすべてチェックします。
:::

::: solution exr:mlch-lean
手書きの証明は @ex:mlch-one-line のものです。補題 `leftUnitor_tensor_hom` は、$\lambda_{B \otimes C} = (\lambda_B \otimes 1_C) \circ \alpha_{I, B, C}^{-1}$ 形式の @thm:mnct-kelly の最初の方程式です。その後、2 つのアソシエーター $\alpha_{I, B, C}$ がキャンセルされます。 $\alpha$ の自然性により $\lambda_B$ が前面に移動し、三角形で証明が終了します。

```lean
import Mathlib.Tactic.CategoryTheory.Monoidal.Basic
open CategoryTheory MonoidalCategory

example {V : Type*} [Category V] [MonoidalCategory V] (A B C : V) :
    (ρ_ A).hom ▷ B ▷ C ≫ (α_ A B C).hom =
      (α_ A (𝟙_ V) B).hom ▷ C ≫ (α_ A (𝟙_ V ⊗ B) C).hom ≫
        A ◁ (α_ (𝟙_ V) B C).hom ≫ A ◁ (λ_ (B ⊗ C)).hom := by
  monoidal

example {V : Type*} [Category V] [MonoidalCategory V] (A B C : V) :
    (ρ_ A).hom ▷ B ▷ C ≫ (α_ A B C).hom =
      (α_ A (𝟙_ V) B).hom ▷ C ≫ (α_ A (𝟙_ V ⊗ B) C).hom ≫
        A ◁ (α_ (𝟙_ V) B C).hom ≫ A ◁ (λ_ (B ⊗ C)).hom := by
  rw [← whiskerLeft_comp, leftUnitor_tensor_hom, Iso.hom_inv_id_assoc,
    ← associator_naturality_middle, ← comp_whiskerRight_assoc,
    MonoidalCategory.triangle]
```

最初の証明では、どの公理が使用されているかがわかりません。 2 番目はテキストの順序で示しています。
:::

::: solution exr:mlch-termination
1. $m(w)$ を、$w$ のすべての積 $u \otimes v$ の $u$ の文字数の合計とします。各 $I$ は 1 文字としてカウントされます。アソシエータのステップは、@prop:mlch-routes のように、$m$ を $x$ の文字数だけ下げます。ステップ $I \otimes x \to x$ は、左因子が 1 文字の積を削除します。ステップ $x \otimes I \to x$ は、左側の係数 $x$ を持つ積を削除します。どちらも 1 文字ずつ減りますので、この部分の積の左因数は大きくなりません。したがって、それぞれのケースで $m$ は少なくとも $1$ 低下します。
2. 文字数に関しては帰納法を使用します。 1 文字の単語は $s = r(s)$ または $I = r(())$ です。 $w = u \otimes v$ からはステップを開始しないでください。したがって、$u$ は最初の種類のステップにより製品ではなく、$u \neq I$ は 2 番目の種類のステップにより製品ではありません。したがって、$u = s$ は $S$ の文字です。 $v$ から始まるステップはないため、一部の $p$ については $v = r(p)$ になります。 $p = ()$ の場合は $v = I$ と、3 番目の種類のステップが可能です。つまり、$p \neq ()$と$w = s \otimes r(p) = r(s \, p)$です。
3. $m \ge 0$ 以降、最大 $m(v)$ ステップがあり、シーケンスはステップが開始しないワード $w$ で終了します。パート 2 までに、一部の $p$ については $w = r(p)$。ステップは平易な言葉では変わらないので、$p = \bar w = \bar v$。
:::

::: solution exr:mlch-composite-functor
$\varphi$、$\varphi'$、$\varphi''$を$F$、$F'$、$F'' = F' \circ F$の構造とする。次に$\varphi''_{A, B} = F'(\varphi_{A, B}) \circ \varphi'_{F(A), F(B)}$と$\varphi''_0 = F'(\varphi_0) \circ \varphi'_0$。 @eq:mlch-standard-map の標準マップは次の条件を満たすと主張します。
$$ \varphi''_v = F'(\varphi_v) \circ \varphi'_v $$
各ワード $v$ に対して、$\varphi'_v$ はオブジェクト $F(X_s)$ の $F'$ の標準マップです。文字の場合、3 つのマップはすべて恒等式であり、$I$ の場合、それは $\varphi''_0$ の式になります。製品の場合、$\varphi'$ の自然性により、
$$ \begin{aligned} \varphi''_{v \otimes w} &= F'(\varphi_{v(X), w(X)}) \circ \varphi'_{F(v(X)), F(w(X))} \circ \bigl( F'(\varphi_v) \otimes F'(\varphi_w) \bigr) \circ (\varphi'_v \otimes \varphi'_w) \\ &= F'(\varphi_{v(X), w(X)}) \circ F'(\varphi_v \otimes \varphi_w) \circ \varphi'_{v(FX), w(FX)} \circ (\varphi'_v \otimes \varphi'_w) = F'(\varphi_{v \otimes w}) \circ \varphi'_{v \otimes w} . \end{aligned} $$
オブジェクトでは、両方の関手が各エントリに $F' \circ F$ を適用します。射 $f \colon \mathbf{X} \to \mathbf{Y}$ の場合、次のようになります。
$$ G_{F'}(G_F(f)) = \varphi_{F\mathbf{Y}}'^{-1} \circ F' \bigl( \varphi_{\mathbf{Y}}^{-1} \circ F(f) \circ \varphi_{\mathbf{X}} \bigr) \circ \varphi'_{F\mathbf{X}} = \varphi_{\mathbf{Y}}''^{-1} \circ F''(f) \circ \varphi''_{\mathbf{X}} = G_{F''}(f) . $$
:::

::: hint exr:mlch-direct
@exr:mlch-termination により、各単語には通常の形式へのルートが含まれます。 $m$ の帰納法によって、それらのすべてが同じ形式射を与えることを示します。 1 つの単語からの 2 つのステップが重複する場合は、次のような種類があります。

- 五角形で閉じられた 2 つのアソシエーター。
- $(I \otimes y) \otimes z$、$(x \otimes I) \otimes z$、$(x \otimes y) \otimes I$。それぞれアソシエーターがあり、ユニットが削除され、@thm:mnct-kelly の最初の方程式、三角形、および @thm:mnct-kelly の 2 番目の方程式によって閉じられます。
- $I \otimes I$ にはユニットを削除する 2 つの方法があり、$\lambda_I = \rho_I$ によって閉じられます。

他のすべてのペアは、$\alpha$、$\lambda$、$\rho$ の自然性により、また $\otimes$ が関手であるため、平方になります。
:::
