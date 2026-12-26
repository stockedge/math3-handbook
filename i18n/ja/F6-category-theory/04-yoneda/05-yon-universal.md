---
title: 普遍的な性質
---

以前のボリュームでは、オブジェクトからのマップまたはオブジェクトへのマップが何を行うかによって、いくつかのオブジェクトが定義されていました。自由基、多項式環、テンソル積が例です。各定義の後には、オブジェクトが同型まで一意であるという証明が続き、各証明は同じ議論でした。このセクションでは、これらの定義を表現として書き、一意性を一度証明します。

## 普遍的な要素

米田の補題により、自然変換 $\operatorname{Hom}(-, A) \Rightarrow F$ は 1 つの要素 $a \in F(A)$ になります。変換 $\alpha^a$ は、$f \colon Y \to A$ を $F(f)(a)$ に送信します。各マップが全単射である場合、これはまさに同型写像であり、これは $(A, a)$ ペアの特性です。

::: definition def:yon-universal-element (普遍的な要素)
$\mathcal{C}$ を局所的な小さなカテゴリとし、$F$ を $\mathcal{C}$ のプレシーフとします。 $F$ の **ユニバーサル要素** は、オブジェクト $A$ と要素 $a \in F(A)$ のペア $(A, a)$ であり、各オブジェクト $Y$ および各 $y \in F(Y)$ に対して、$F(f)(a) = y$ との射 $f \colon Y \to A$ が 1 つだけ存在します。関手 $G \colon \mathcal{C} \to \mathsf{Set}$ の場合、ユニバーサル要素は $(A, a)$ と $a \in G(A)$ のペアであり、$Y$ および $y \in G(Y)$ ごとに $G(f)(a) = y$ を持つ $f \colon A \to Y$ が 1 つだけ存在します。
:::

::: lean def:yon-universal-element
:::

::: proposition prop:yon-universal (普遍的な要素は表現である)
$F$ を局所的な小さなカテゴリのプレシーフとします。 $(A, a)$ のペアは、まさに $\alpha^a \colon \operatorname{Hom}(-, A) \Rightarrow F$ が自然同型である場合、$F$ の普遍的な要素です。したがって、$F$ の表現 $(A, \alpha)$ は、$\alpha \mapsto (A, \alpha_A(1_A))$ による普遍的な要素と一致します。関手 $\mathcal{C} \to \mathsf{Set}$ と $\operatorname{Hom}(A, -)$ にも同じことが当てはまります。
:::

::: proof
マップ $\alpha^a_Y$ は $f$ を $F(f)(a)$ に送信します。したがって、$(A, a)$ は、各 $\alpha^a_Y$ が全単射の場合、つまり、自然変換 $\alpha^a$ が @thm:fnt-componentwise-iso による同型写像である場合に、まさに普遍的になります。 @thm:yon-lemma により、すべての $\alpha \colon \operatorname{Hom}(-, A) \Rightarrow F$ は、正確に 1 つの $a$、つまり $a = \alpha_A(1_A)$ の $\alpha^a$ になります。共変の場合は、@cor:yon-covariant から同様に続きます。
:::

::: lean prop:yon-universal
:::

定理が $(A, a)$ が何らかの関手の普遍的な要素であると言うとき、$A$ は $a$ とともに **普遍的な性質** を持つと言います。 @sec:yon-representable の例はユニバーサル プロパティです。冪集合の場合、$(\{0, 1\}, \{1\})$ は $\mathcal{P}$ のユニバーサル要素です。各サブセット $T \subseteq Y$ は、正確に 1 つのマップ $f \colon Y \to \{0, 1\}$ の $f^{-1}(\{1\})$ です。グループの場合、$(\mathbb{Z}, 1)$ は忘却関手の普遍的な要素です。

## 以前のボリュームのユニバーサル プロパティ

以下の各定理は、それぞれの巻で証明されました。ここではそれは普遍的な要素として読み取られます。

::: example ex:yon-universal (表現としての普遍的なプロパティ)
1. *自由なグループ* $S$ をセットとします。 $G$ をマップのセット $S \to G$ に送信し、$\psi$ を $f \mapsto \psi \circ f$ に送信する関手 $\mathsf{Grp} \to \mathsf{Set}$ には、ユニバーサル要素 $(F(S), \iota)$ があり、$\iota \colon S \to F(S)$ にはジェネレーターが含まれています。これは A3、@thm:pres-universal です。各マップ $f \colon S \to G$ に対して、$\varphi \circ \iota = f$ との準同型 $\varphi$ が 1 つだけ存在します。
2. *多項式リング。* $R$ を可換リングとします。関手 $\mathsf{CRing} \to \mathsf{Set}$、$S \mapsto \operatorname{Hom}(R, S) \times S$ にはユニバーサル要素 $(R[x], (\iota, x))$ があり、$\iota \colon R \to R[x]$ には定数が含まれています。こちらはA4、@prop:pring-universalです。
3. *分数体。* $R$ を整数領域とし、$\mathcal{F}$ を体と環準同型写像の圏とします。 $K$ を単射準同型射の集合 $R \to K$ に送信する関手 $\mathcal{F} \to \mathsf{Set}$ は、ユニバーサル要素 $(\operatorname{Frac} R, a \mapsto a/1)$ を持ちます。こちらはA4、@thm:idom-universalです。体の準同型は単射であるため、関手は射を正しい集合のマップに送信します。
4. *リングの商* $I$ をリング $R$ の理想とする。 $S$ を $I \subseteq \ker \varphi$ を含む準同型射のセット $\varphi \colon R \to S$ に送信する関手 $\mathsf{Ring} \to \mathsf{Set}$ は、$\pi(a) = a + I$ を含むユニバーサル要素 $(R/I, \pi)$ を持ちます。こちらはA4、@prop:rquo-universalです。
5. *テンソル積。* $V$ と $W$ を $K$ 上のベクトル空間とする。 $U$ を双線形マップ $V \times W \to U$ のセットに送信する関手 $\mathsf{Vect}_K \to \mathsf{Set}$ には、ユニバーサル要素 $(V \otimes W, \otimes)$ があります。これはテンソル積 (A2、@def:tp-tensor-product) の定義です。
6. *スペースの積。* $X$ と $Y$ をスペースとします。 $\mathsf{Top}$ のプレシーフ $Z \mapsto \operatorname{Hom}(Z, X) \times \operatorname{Hom}(Z, Y)$ には、ユニバーサル要素 $(X \times Y, (p_1, p_2))$ があります。セット $Z \to X \times Y$ のマップはその 2 つの座標によって決定され、それらが G1 によって @thm:spq-product-universal になるとき、正確に連続します。
7. *商空間。* $q \colon X \to Y$ を商マップとします。各セット $q^{-1}(y)$ 上で定数である連続マップのセット $g \colon X \to Z$ に $Z$ を送信する関手 $\mathsf{Top} \to \mathsf{Set}$ は、ユニバーサル要素 $(Y, q)$ を持ちます。 G1、@thm:spq-quotient-universalです。
:::

パート 1 から 5 および 7 では、関手は共変であり、射 $f$ は $A$ から外れます。パート 6 では、これは presheaf であり、射 $f$ は $A$ に入ります。 @fig:yon-universal は、これらのプロパティのうち 4 つを 1 つの三角形として描画します。指定されたマップ $a$、テスト マップ $y$、および $F(f)(a) = y$ との 1 つの射 $f$ は破線です。

::: figure fig:yon-universal {fig=f6-yon-universal width=1.0}
4つの普遍的な性質をひとつの形に。各三角形で、上の矢印はユニバーサル要素 $a$、斜めの矢印はテスト要素 $y$、破線の矢印は $a$ を $y$ に運ぶ 1 つの射です。各パネルは、それぞれのボリュームの文字を使用します。左から右へ: $S$ 上の自由群 (A3)、商リング $R/I$ (A4)、テンソル積 $V \otimes W$ (A2)、および $X$ の商空間 $Y$ (G1)。プログラムは小さなデータの各プロパティをチェックします。 $s$ および $t$ のフリー グループでは、$S_3$ の $s \mapsto (1\,2)$ および $t \mapsto (1\,2\,3)$ では、最大 $3$ の長さの短縮されたワードのマップがプロダクトを尊重します。各 $n \le 6$ について、$1$ を尊重するマップ $\mathbb{Z}/6 \to \mathbb{Z}/n$ は、$n$ が $6$ を除算するときに正確に存在します。 $2^{16}$ マップ $\mathbb{F}_2^2 \times \mathbb{F}_2^2 \to \mathbb{F}_2$ のうち、正確に $16$ は双線形であり、$\mathbb{F}_2^4$ の各線形形式に 1 つあります。 4 つの点を持つセット $X$ 上の各 $355$ トポロジについて、$q \colon X \to Y$ を 2 つの点を結合した商とします。次に、$g \mapsto g \circ q$ は、$Y$ からシェルピンスキー空間への連続マップを、接着されたペア上で一定である $X$ からの連続マップと照合します。
:::

## ユニークさ、一度

以前の各巻では、そのオブジェクトが同型に至るまで一意であることが証明されました。米田補題はこれらすべての証明を一度に与えます。

::: theorem thm:yon-unique (普遍的な要素はユニークです)
$F$ を局所的な小さなカテゴリのプレシーフとし、$(A, a)$ と $(B, b)$ を $F$ のユニバーサル要素とします。 $F(h)(b) = a$ には射 $h \colon A \to B$ が 1 つだけあり、$h$ は同型射です。関手 $G \colon \mathcal{C} \to \mathsf{Set}$ の場合、$G(h)(a) = b$ を持つ $h \colon A \to B$ が 1 つだけ存在し、これは同型写像です。
:::

::: proof
@prop:yon-universal、$\alpha^a \colon \operatorname{Hom}(-, A) \Rightarrow F$、$\alpha^b \colon \operatorname{Hom}(-, B) \Rightarrow F$ は自然同型です。したがって、$\gamma = (\alpha^b)^{-1} \circ \alpha^a$ は、$\operatorname{Hom}(-, A)$ から $\operatorname{Hom}(-, B)$ への自然同型写像です。 $h = \gamma_A(1_A)$ との同型写像 $h \colon A \to B$ の @cor:yon-iso、$\gamma = \operatorname{Hom}(-, h)$ によって。次に、$\alpha^b_A(h) = \alpha^a_A(1_A)$、つまり $F(h)(b) = a$ となります。 $h' \colon A \to B$ に $F(h')(b) = a$ も含まれる場合、$\alpha^b_A$ は単射であるため、$\alpha^b_A(h') = \alpha^b_A(h)$、および $h' = h$ になります。共変の場合は @cor:yon-covariant と同じか、最初のケースを $\mathcal{C}^{\mathrm{op}}$ に適用します。
:::

::: lean thm:yon-unique
:::

@ex:yon-universal に適用すると、定理は次のようになります。 $S$ 上の 2 つの自由グループは、$S$ を固定する 1 つの同型写像によって同型です。 $V$ と $W$ の 2 つのテンソル積は、$v \otimes w$ を $v \otimes' w$ に送信する 1 つの線形マップによって同型です。これは、A2 のパート 2、@thm:tp-universal です。 $X$ と $Y$ の 2 つの積は、投影を尊重する正確に 1 つのマップによって同型です。以前はこれらはそれぞれ個別の証明でしたが、現在はそれぞれが 1 行になっています。

この定理は、「自由群」または「テンソル積」が適切な名前である理由も説明しています。オブジェクトは一意ではありませんが、任意の 2 つの選択肢は 1 つの優先同型によってリンクされており、一方の選択肢から作成されたすべての構造はそれに沿って他方の選択肢に移動します。

::: check chk:yon-universal
1. 多項式環 $R[x, y]$ を関手 $\mathsf{CRing} \to \mathsf{Set}$ のユニバーサル要素として 2 つの変数に記述します。
2. $(\{0, 1\}, \{0\})$ も $\mathcal{P}$ の普遍的な要素ですか?もしそうなら、@thm:yon-unique と $(\{0, 1\}, \{1\})$ の間の同型 $h$ は何ですか?
3. $X$と$Y$をセットとします。 2 つの突起を持つ製品 $X \times Y$ は、$\mathsf{Set}$ のどのプレシーフのどのユニバーサル エレメントですか?
:::
