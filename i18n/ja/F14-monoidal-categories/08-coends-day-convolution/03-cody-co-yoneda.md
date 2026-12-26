---
title: 共米田補題
---

どの関手が接着しやすいですか? @sec:cody-opening で見たように、$X \times_G G$ の各クラスには $(x, 1)$ のペアが 1 つ含まれます。ホム関手は各圏にわたってこの性質を持っています。

## 一本の矢

$\mathcal{C}$ を恒等式のほかに 2 つのオブジェクト $0$ および $1$ と 1 つの射 $f \colon 0 \to 1$ を持つ圏とする。関手 $F \colon \mathcal{C} \to \mathsf{Set}$ は集合のマップです。 $F(0) = \{p, q, r\}$ と $F(1) = \{s, t\}$ を $f p = f q = s$ と $f r = t$ と組み合わせます。プレシーフ $W = \mathcal{C}(-, 1)$ を $F$ に接着します。 $W(0) = \{f\}$ と $W(1) = \{1\}$ のセットがあるため、$(f, p)$、$(f, q)$、$(f, r)$、$(1, s)$、$(1, t)$ の 5 つのペアがあります。 $f = 1 f$ なので、ルール @eq:cody-functor-gluing は $(f, x) = (1 f, x) \sim (1, f x)$ を与えます。つまり、$(f, p) \sim (1, s)$、$(f, q) \sim (1, s)$、$(f, r) \sim (1, t)$です。 2 つのクラスが残り、それぞれに ID (@fig:cody-co-yoneda) とのペアが 1 つだけ含まれます。商はセットの$F(1)$となります。

::: figure fig:cody-co-yoneda {fig=f14-cody-co-yoneda width=0.85}
1 つの矢印 $f$ を持つカテゴリの $\mathcal{C}(x, 1) \times F(x)$ の coend。上の行には $0$ のペアがあり、下の行には $1$ のペアがあります。各矢印は、$f$ を 2 番目のエントリに適用します。シェーディングされたクラスには、ID とのペアが 1 つだけあります。
:::

## 補題

セット $S$ と $\mathcal{E}$ のオブジェクト $E$ の場合、$S \cdot E$ は、$E$ のコピー (存在する場合) の余積とします ($s \in S$ が存在する場合)。射 $S \cdot E \to Z$ は射 $v_s \colon E \to Z$ の族であるため、
$$ \mathcal{E}(S \cdot E, Z) \cong \mathsf{Set}(S, \mathcal{E}(E, Z)) . $$ {#eq:cody-copower}
$\mathcal{E} = \mathsf{Set}$ の場合、$S \cdot E$ は $S \times E$ です。

::: theorem thm:cody-co-yoneda (共米田補題)
$\mathcal{C}$ を局所的な小さなカテゴリとし、$a$ を $\mathcal{C}$ のオブジェクトとする。

1. $F \colon \mathcal{C} \to \mathsf{Set}$ を関数とします。マップ $\mathcal{C}(x, a) \times F(x) \to F(a)$、$(h, s) \mapsto h s$ はユニバーサル カウエッジを形成します。それで
$$ F(a) \cong \int^x \mathcal{C}(x, a) \times F(x) . $$ {#eq:コーディ・コ・ヨネダ}
2. より一般的には、$F \colon \mathcal{C} \to \mathcal{E}$ を余積 $\mathcal{C}(x, a) \cdot F(y)$ が存在するような関手とする。次に、$F(a) \cong \int^x \mathcal{C}(x, a) \cdot F(x)$。$h \colon x \to a$ のコンポーネントは $F(h) \colon F(x) \to F(a)$ です。
3. $F \colon \mathcal{C} \to \mathsf{Set}$ の場合、マップ $F(a) \to \mathsf{Set}(\mathcal{C}(a, x), F(x))$、$s \mapsto (h \mapsto h s)$ はユニバーサル ウェッジを形成します。それで
$$ F(a) \cong \int_x \mathsf{Set}(\mathcal{C}(a, x), F(x)) . $$ {#eq:コーディ・ヨネダ・エンド}

これらすべての同型は、$a$ と $F$ では自然です。
:::

パート 1 は **共米田補題** です。第 3 部は米田補題で、終わりとして書かれています。

::: proof
*パート 2.* $\mathcal{C}(-, a) \cdot F$ から $Z$ までのカウエッジは、射 $v_{x, h} \colon F(x) \to Z$ のファミリーであり、各 $h \colon x \to a$ に 1 つずつあります。 $g \colon x \to x'$ および $h \colon x' \to a$ のカウエッジ条件は次のとおりです。
$$ v_{x, h \circ g} = v_{x', h} \circ F(g) . $$ {#eq:cody-co-yoneda-cowedge}
$v_{x, h} = F(h)$ファミリーはそれを満たします。ここで、$v$ を任意のカウエッジとします。すべての $h$ に対して、$u \circ F(h) = v_{x, h}$ を持つ $u \colon F(a) \to Z$ が 1 つだけ必要です。 $h = 1_a$ の場合、これは $u = v_{a, 1}$ となりますので、$u$ は最大 1 つです。そして、$u = v_{a, 1}$ は機能します。@eq:cody-co-yoneda-cowedge と $x' = a$ および $h$ の代わりの ID により、各 $g \colon x \to a$ に対して $v_{x, g} = v_{a, 1} \circ F(g)$ が与えられます。

*パート 1* は、$\mathcal{E} = \mathsf{Set}$ のパート 2 です。

*パート 3.* 集合 $\mathsf{Set}(\mathcal{C}(a, x), F(x))$ は、関手 $\mathcal{C}(a, -)$ および $F$ の @prop:kan-end-nat のホーム集合です。そこで与えられた証明は、自然な変換がセットを形成するときはいつでも機能します。米田補題 (@thm:yon-lemma) によれば、それらは成り立ち、$s \mapsto (h \mapsto h s)$ は $F(a)$ からそれらへの全単射です。

*自然性* は、$k \colon a \to a'$ の場合は $k (h s) = (k h) s$ から、$\theta \colon F \Rightarrow F'$ の場合は $\theta(h s) = h \, \theta(s)$ から続きます。
:::

グループ $\mathcal{C} = \mathsf{B}G$ では、パート 1 は $G \times_G Y \cong Y$ となります。プレシーフ $W$ の場合、$\mathcal{C}^{\mathrm{op}}$ の補題は次のようになります。
$$ W(a) \cong \int^x W(x) \times \mathcal{C}(a, x) . $$ {#eq:cody-co-yoneda-presheaf}
したがって、@thm:kan-density のように、各プレシーフは表現可能なものから接着されます。

## 微積分の法則

すべてのエンドとコエンドが存在すると想定されます。

1. *ホム。* $\mathcal{E}(X, \int_c T) \cong \int_c \mathcal{E}(X, T)$ と $\mathcal{E}(\int^c T, X) \cong \int_c \mathcal{E}(T, X)$ (@prop:cody-hom)。
2. *注文* 2 つのエンドを交換することができ、2 つのコエンド (@thm:cody-fubini) も交換できます。
3. *Colimits.* colimits を維持する関手は coend を維持します (@prop:cody-existence)。したがって、$S \times -$ と $S \cdot -$ は同様です。 2 つ目はアイデンティティ関手の共積であり、通勤 (@cor:lim-commute) をコリミットします。
4. *Yoneda.* 積分符号の下のホム関手は削除できます (@thm:cody-co-yoneda)。
5. *自然性。* 関数子として $T \cong T'$ の場合、それらはこの同型まで同じウェッジを持ち、したがって同型エンドと共エンドになります。
6. *オブジェクトをテストします。* $Z$ で $\mathcal{E}(A, Z) \cong \mathcal{E}(B, Z)$ が自然に存在する場合は、$A \cong B$ ($\mathcal{E}^{\mathrm{op}}$ の場合は @cor:yon-iso)。

::: proposition prop:cody-kan (Kan 拡張を共同エンドとして残しました)
$K \colon \mathcal{C} \to \mathcal{D}$ と $F \colon \mathcal{C} \to \mathcal{E}$ を関手とし、$\mathcal{C}$ は小さく、$\mathcal{D}$ は局所的に小さく、$\mathcal{E}$ は局所的に小さく共完全です。次に、$L(d) = \int^c \mathcal{D}(K(c), d) \cdot F(c)$ は、$K$ に沿った $F$ の左 Kan 拡張です。
:::

::: proof
@thm:cody-fubini のパート 1 の双対により、$L$ は関手になります。 $S \colon \mathcal{D} \to \mathcal{E}$ を関数とします。 @prop:kan-end-nat、ルール 1 および @eq:cody-copower により、
$$ \begin{aligned} \operatorname{Nat}(L, S) &= \int_d \mathcal{E}\Bigl( \int^c \mathcal{D}(K(c), d) \cdot F(c), \, S(d) \Bigr) \cong \int_d \int_c \mathsf{Set}\bigl( \mathcal{D}(K(c), d), \mathcal{E}(F(c), S(d)) \bigr) \\ &\cong \int_c \int_d \mathsf{Set}\bigl( \mathcal{D}(K(c), d), \mathcal{E}(F(c), S(d)) \bigr) \cong \int_c \mathcal{E}(F(c), S(K(c))) = \operatorname{Nat}(F, S \circ K) . \end{aligned} $$
2 行目では、@eq:cody-interchange を使用し、次に関手 $d \mapsto \mathcal{E}(F(c), S(d))$ とオブジェクト $K(c)$ に @eq:cody-yoneda-end を使用します。

$\mathcal{D}$ が大きい場合は、これらの端が存在することを示す必要があります。すべての $c'$ と $c$ について、末尾の $\int_d \mathsf{Set}(\mathcal{D}(K(c), d), \mathcal{E}(F(c'), S(d)))$ は @eq:cody-yoneda-end によって存在し、それは $\mathcal{E}(F(c'), S(K(c)))$ です。 $\mathcal{C}$ は小さいため、$c$ を超える端が存在します。したがって、@thm:cody-fubini のパート 3 が適用されます。つまり、2 行目の先頭に二重端が存在し、最初の行の末尾にも二重端が存在します。その要素は、@prop:kan-end-nat の証明と同様に、自然変換 $L \Rightarrow S$ であるため、これらはセットを形成します。

$S$ では全単射が自然です。 $S = L$ の場合、$\eta \colon F \Rightarrow L \circ K$ を $1_L$ のイメージにします。当然のことながら、$\beta \colon L \Rightarrow S$ は $\beta K \circ \eta$ になります。したがって、各 $\alpha \colon F \Rightarrow S \circ K$ は、ちょうど 1 つの $\beta$ (@def:kan-left) に対して $\beta K \circ \eta$ になります。
:::

セットの場合、これは @prop:kan-coend-formula です。

::: check chk:cody-co-yoneda
1. 矢印が 1 つの例では、ペアをリストして $\int^x \mathcal{C}(x, 0) \times F(x)$ を計算します。
2. @eq:cody-co-yoneda の $(h, s)$ のクラスに同一性を持つペアはどれですか?
3. $S$ をセット、$\mathcal{C}$ を小さなカテゴリとします。ルールを使用して $\mathsf{Set}(\int^x \mathcal{C}(x, a), S) \cong S$ を表示します。共変変数に依存しない関手の余端である $\int^x \mathcal{C}(x, a)$ とは何ですか?
:::
