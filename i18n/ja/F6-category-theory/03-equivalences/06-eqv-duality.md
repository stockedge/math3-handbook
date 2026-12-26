---
title: 二重性
---

最も有用な等価性の一部は、矢印を逆にします。空間とその双対、集合とその力の集合、グループとそのキャラクター。いずれの場合も、ある方向のマップは他の方向のマップを与えます。

## 二重等価性

::: definition def:eqv-dual (二重等価性)
$\mathcal{C}$ と $\mathcal{D}$ の間の **二重等価性** は、カテゴリ $\mathcal{C}^{\mathrm{op}} \simeq \mathcal{D}$ の等価性です。したがって、$\mathcal{C}$ と $\mathcal{D}$ は **二重に等価です**。
:::

::: lean def:eqv-dual
:::

書き出すと、双対同値は、自然同型 $1_{\mathcal{C}} \cong G \circ F$ および $1_{\mathcal{D}} \cong F \circ G$ を持つ反変関手 $F \colon \mathcal{C} \to \mathcal{D}$ および $G \colon \mathcal{D} \to \mathcal{C}$ のペアになります。 2 つの反変関手の合成は共変であるため、両方の合成は通常の意味での関手です。この基準によれば、反変関手は、各マップ $\mathcal{C}(X, Y) \to \mathcal{D}(F(Y), F(X))$ が全単射であり、$\mathcal{D}$ の各オブジェクトが何らかの $F(X)$ と同型である場合に正確に双対同値の一部となります。

## 有限次元の空間

::: theorem thm:eqv-dual-vect (二重空間は二重性です)
関手 $V \mapsto V^{*}$、$T \mapsto T'$ は、それ自体と $\mathsf{FinVect}_K$ の二重等価です。つまり、$\mathsf{FinVect}_K^{\mathrm{op}} \simeq \mathsf{FinVect}_K$。
:::

::: proof
$D \colon \mathsf{FinVect}_K^{\mathrm{op}} \to \mathsf{FinVect}_K$ を双対空間関手とし、逆に反変関手として読み取られる $D$ 自体を逆候補とします。どちらのコンポジットも、$V$ を $V^{**}$ に送信し、$T$ を $T''$ に送信します。評価マップ $E_V \colon V \to V^{**}$ は @thm:fnt-double-dual によって自然であり、有限次元 (A2、@thm:dual-double-dual) での同型写像です。したがって、$E$ は、$\mathsf{FinVect}_K$ 上の関手の自然同型写像 $1 \Rightarrow D \circ D^{\mathrm{op}}$ です。反対のカテゴリで読み取ると、逆 $E_V^{-1}$ は $\mathsf{FinVect}_K^{\mathrm{op}}$ 上で自然同型 $1 \Rightarrow D^{\mathrm{op}} \circ D$ を与えます。 @fig:eqv-dual-vect は $E$ の自然性二乗を示します。
:::

::: lean thm:eqv-dual-vect
:::

線形代数の 2 つの方向がここで出会います。第 2 章では、$\mathbb{Q}$ 上で $V \to V^{*}$ の同型写像族は自然ではない (@thm:fnt-no-natural-dual) ことを示しました。この定理は何か違うことを言っています。圏はその反対のものと等価であり、等価なものは双対なものです。部分空間 $U \subseteq V$ は商 $V^{*} \to U^{*}$ に、単射写像は全射写像に進み、$T$ のカーネルは $T'$ のコーカーネルに対応します。

::: figure fig:eqv-dual-vect {fig=f6-eqv-dual-vect width=0.8}
二重空間では矢印が反転します。上: 線形マップ $T \colon V \to W$。中央: デュアル $T' \colon W^{*} \to V^{*}$。下: $T'' \colon V^{**} \to W^{**}$、アクセントカラーの評価マップ。プログラムは、$V = K^2$ と $W = K^3$ の 2 つの要素を使用してフィールド上で動作します。 $T \mapsto T'$ が $64$ 線形マップ $V \to W$ と $64$ 線形マップ $W^{*} \to V^{*}$ の間の全単射であること、およびそれぞれの $T'' \circ E_V = E_W \circ T$ をチェックします。
:::

## 有限集合とブール代数

ブール代数は、演算 $\wedge$ および $\vee$、補数 $b \mapsto b'$、要素 $0$ および $1$ を含む集合 $B$ です。演算 $\wedge$ と $\vee$ は結合的かつ可換的であり、相互に分散されます。また、$b \vee 0 = b \wedge 1 = b$、$b \vee b' = 1$、$b \wedge b' = 0$ も同様です。 $\mathcal{P}(X)$ と $\cap$、$\cup$、相補的な $\varnothing$、$X$ の冪集合が主な例です。これらの演算のみを使用する集合の部分集合の法則はすべて公理に従います。 $b \le c$ という注文は $b \wedge c = b$ を意味します。ブール代数の準同型により、$\wedge$、$\vee$、補数、$0$、$1$ が維持されます。 $\mathsf{FinBool}$ を有限ブール代数とその準同型写像の範疇とします。

マップ $f \colon X \to Y$ は逆イメージ $f^{-1} \colon \mathcal{P}(Y) \to \mathcal{P}(X)$ を与え、$f^{-1}$ は共通部分、和集合、および補数を保持します。これは第 2 章の反変累乗関数関数であり、値は $\mathsf{FinBool}$ になります。

::: theorem thm:eqv-boolean (Finite sets and finite Boolean algebras) {lean="none: this library has the functor, but not the proof that it is an equivalence"}
反変関手 $\mathcal{P} \colon \mathsf{FinSet} \to \mathsf{FinBool}$、$X \mapsto \mathcal{P}(X)$、$f \mapsto f^{-1}$ は双対同値です。つまり$\mathsf{FinSet}^{\mathrm{op}} \simeq \mathsf{FinBool}$。
:::

::: proof
*完全かつ忠実。* $X$ と $Y$ を有限集合とし、$h \colon \mathcal{P}(X) \to \mathcal{P}(Y)$ を準同型射とします。 $x \ne x_1$ および $h(\varnothing) = \varnothing$ の $\{x\} \cap \{x_1\} = \varnothing$ であるため、セット $h(\{x\})$、$x \in X$ はペアごとに素です。 $X$ はその点の有限和集合であるため、それらの和集合は $h(X) = Y$ です。したがって、各 $y \in Y$ は 1 つのセット $h(\{x\})$ 内にあり、$f(y) = x$ とします。次に、$h(S)$ は、$x \in S$ の $h(\{x\})$ の和集合、つまり $\{y : f(y) \in S\} = f^{-1}(S)$ です。ということで$h = f^{-1}$。マップ $f$ は、$f^{-1}(\{x\}) = h(\{x\})$ 以降、$h$ によって修正されています。したがって、$f \mapsto f^{-1}$ は、マップ $Y \to X$ から準同型写像 $\mathcal{P}(X) \to \mathcal{P}(Y)$ への全単射です。

*それぞれの有限ブール代数は累乗集合です。* $B$ を有限とします。アトムは、$B \setminus \{0\}$ の最小要素です。 $A$ を原子の集合とし、$h(b) = \{a \in A : a \le b\}$ とします。原子 $a$ および任意の $b$ の場合、要素 $a \wedge b$ は、$a \wedge b \le a$ 以降、$0$ または $a$ になります。 $a \wedge b = 0$の場合は$a = a \wedge (b \vee b') = a \wedge b'$。したがって、$a$ は、$b \wedge b' = 0$ 以降、$b$ または $b'$ の下にあり、両方の下にはありません。したがって、$h(b') = A \setminus h(b)$。また、$a \le b$ と $a \le c$ のときは $a \le b \wedge c$、したがって $h(b \wedge c) = h(b) \cap h(c)$ になります。 De Morgan によると、$h$ は $\vee$ も維持し、$h(0) = \varnothing$、$h(1) = A$ も維持します。したがって、$h$ は準同型 $B \to \mathcal{P}(A)$ です。

$B$ は有限であるため、各要素 $b \ne 0$ の下には原子があります。 $b \ne c$ の場合は $b \wedge c' \ne 0$ または $c \wedge b' \ne 0$、それ以外の場合は $b \le c \le b$ です。 $b \wedge c'$ より下の原子は $h(c)$ ではなく $h(b)$ にあるため、$h$ は単射的です。 $S \subseteq A$ の場合、$s$ を $S$ の結合にします。 $a \wedge t$ は $0$ であるか、$a$ と $t$ の両方に等しいため、原子 $a \notin S$ は $0$ の各 $t \in S$ と一致します。したがって、分配性による $a \wedge s = 0$、および $h(s) = S$。したがって、$h$ は同型 $B \cong \mathcal{P}(A)$ であり、$\mathcal{P}$ は同型までのすべてのオブジェクトに到達します。
:::

したがって、有限ブール代数には $2^n$ 要素があり、準同型写像 $\mathcal{P}(X) \to \mathcal{P}(Y)$ はちょうど 1 つのマップ $Y \to X$ の逆イメージになります。そのうちの$|X|^{|Y|}$があります。 @fig:eqv-boolean は 1 つを示します。

::: figure fig:eqv-boolean {fig=f6-eqv-boolean width=0.85}
$f(1) = f(2) = a$ および $f(3) = b$ を含むマップ $f \colon \{1, 2, 3\} \to \{a, b\}$ の反転イメージ。左: 正方形としてのブール代数 $\mathcal{P}(\{a, b\})$。右: 立方体としての $\mathcal{P}(\{1, 2, 3\})$。アクセント矢印は、$\{a\}$ を $\{1, 2\}$ に、$\{b\}$ を $\{3\}$ に送信します。プログラムは、$f^{-1}$ が準同型であることをチェックし、$\mathcal{P}(\{a, b\})$ から $\mathcal{P}(\{1, 2, 3\})$ までのすべての準同型をカウントします。$2^3 = 8$ があり、各マップ $\{1, 2, 3\} \to \{a, b\}$ に 1 つずつ含まれます。
:::

サブセットがビット マスクとして記述されている場合、反転イメージは短いループになります。 $f^{-1}(S)$ のマスクのビット $i$ は、$S$ のマスクのビット $f(i)$ がセットされるとセットされます。

::: algorithm alg:eqv-boolean (ビットマスク上の反転イメージ)
1. $\{0, \dots, n - 1\}$ の各サブセット $S$ に対して、$0$ から $2^n - 1$ までのマスクとして
2. | $0$ から $m - 1$ までの各 $i$
3. | | $f(i) \in S$の場合、$f^{-1}(S)$に$i$を入れます
:::

::: lean alg:eqv-boolean
:::

```go file=examples/F6/equiv/equiv.go region=boolean
out := make([]int, 1<<n)
for S := range out {
    for i, v := range f {
        if S&(1<<v) != 0 {
            out[S] |= 1 << i // i is in f^{-1}(S) when f(i) is in S
        }
    }
}
```

テスト `TestInverseImageIsABooleanMap` は、$f = (0, 0, 1)$ を 3 点から 2 点に変更します。テーブルが補数、和集合、交差を保持していることを確認し、$\varnothing$ を $\varnothing$ に送信し、セット全体をセット全体に送信します。

## 有限アーベル群

有限アーベル群 $A$ の場合、文字グループは @exr:fnt-character-dual と同様に $\widehat{A} = \operatorname{Hom}(A, \mathbb{Q}/\mathbb{Z})$ です。

::: proposition prop:eqv-finite-abelian (Finite abelian groups are dual to themselves) {lean="none: Mathlib gives the double dual bijection for one finite abelian group but has no category of finite abelian groups, no dual functor and no natural double dual isomorphism, and building these is long"}
反変関手 $A \mapsto \widehat{A}$ は、それ自体と有限アーベル群の圏の二重同値です。
:::

::: proof
@exr:fnt-character-dual により、$A \mapsto \widehat{A}$ は有限アーベル群からそれ自体への反変関手であり、写像 $A \to \widehat{\widehat{A}}$ は恒等関手から合成への自然な同型写像を形成します。これは、$K$ の代わりに $\mathbb{Q}/\mathbb{Z}$ を使用した @thm:eqv-dual-vect の証明です。
:::

空間に関しては、その不変因子を通じて、各有限アーベル群の $A \cong \widehat{A}$ ですが、そのような同型は自然ではありません (@exr:fnt-character-dual)。

## 3 つの有名な二重性

このセクションの双対性には大きなバージョンがあり、それぞれがその分野の主要定理です。それらはここで名前が付けられていますが、証明されていません。

1. *ストーン。* すべてのブール代数は、そのような集合を基底とするコンパクトなハウスドルフ空間の閉じた部分集合と開いた部分集合の代数と同型です。ブール代数は、これらの空間 [@stone1936; @stone1937] と二重に等価です。有限ブール代数の場合、空間はその原子の有限離散空間であり、@thm:eqv-boolean です。
2. *Gelfand.* 単位を持つ可換 $C^{*}$ 代数は、$X \mapsto C(X, \mathbb{C})$ によるコンパクト ハウスドルフ空間と二重に等価です。
3. *Pontryagin.* 局所的にコンパクトなアーベル群は、円内の値を持つ文字によって、それ自体と二重に等価です。有限群の場合、これらは @prop:eqv-finite-abelian の文字です。これは、円 $\mathbb{R}/\mathbb{Z}$ の有限次数の要素が $\mathbb{Q}/\mathbb{Z}$ を形成し、有限群の文字はそれらの値を取るためです。

それぞれの場合において、空間はその上の関数の代数によって記述され、空間の地図はそれが誘起する代数の地図によって記述されるが、これはその逆である。

::: check chk:eqv-duality
1. @thm:eqv-dual-vect の二重性の下では、単射線形マップはどうなりますか?ゼロスペースは何になるのでしょうか？
2. $\mathcal{P}(\{1, 2\})$ から $\mathcal{P}(\{1, 2, 3\})$ までのブール代数の準同型はいくつありますか? $\mathcal{P}(\{1, 2, 3\})$から$\mathcal{P}(\{1, 2\})$へ?
3. $2$ 要素を持つブール代数に対応する有限集合はどれですか? $1$要素を持つものに？
:::
