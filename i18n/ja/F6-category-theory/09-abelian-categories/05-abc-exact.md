---
title: 正確なシーケンスと正確なファンクター
---

このセクションでは、アーベル圏の正確なシーケンスと、それらを保持する関手を定義します。関手は、左側、右側、または両側で正確さを維持できます。ホム関手は左厳密であり、右厳密である必要はありません。右随伴は左完全一致、左随伴は右完全一致です。

## 正確な配列

$\mathcal{A}$ をアーベル関数とし、$f \colon A \to B$ と $g \colon B \to C$ が $g f = 0$ を満たすものとします。 @thm:abc-coimage-image、$f = i e$ による $i \colon \operatorname{im} f \to B$ の画像と $e = \bar f q$ エピ。次に、$g i e = 0$、したがって $g i = 0$、および $i$ は、カーネル $j \colon \ker g \to B$ を $i = j w$ として考慮します。 $w$ が同型である場合、つまり $i$ が $g$ のカーネルである場合、シーケンス $A \to B \to C$ は $B$ で正確です。いくつかの射のシーケンスは、各内部オブジェクトで正確である場合に正確です。 $\mathsf{Mod}_R$ では、これは $f(A) = \ker g$ となります。ベクトル空間では、A2 (@def:quo-exact-sequence) の [[exact-sequence|exact sequence]] になります。

[[short-exact-sequence|short-exact-sequence]] は、正確なシーケンス $0 \to A \xrightarrow{f} B \xrightarrow{g} C \to 0$ です。 $A$ の正確性は、$f$ がモノラルであることを示し、$C$ の正確性は、$g$ がエピであることを示し、$B$ の正確性は、$f$ が $g$ のカーネルであることを示します。 @def:abc-abelian の条件 3 により、$g$ も $f$ のコカーネルになります。同様に、$A \to B$ が $B \to C$ のカーネルである場合、$0 \to A \to B \to C$ は正確に正確であり、$B \to C$ が $A \to B$ のコーカーネルである場合、$A \to B \to C \to 0$ は正確に正確です。 3 つの例が続きます。

1. *有限アーベル群。* @fig:abc-exact は、$0 \to \mathbb{Z}/4 \to \mathbb{Z}/12 \to \mathbb{Z}/3 \to 0$ と外側の群 $\mathbb{Z}/2$ を持つ 2 つのシーケンスを示します。 $C \cong B / f(A)$ 以降の有限群 $|B| = |A| \, |C|$ の短い正確なシーケンス。
2. *ベクトル空間。* $\mathsf{Vect}_K$ では、すべての短い正確なシーケンスが分割されます: $B \cong A \oplus C$ (@prop:quo-split)。
3. *分割シーケンス。* モジュール $A$ および $C$ の場合、シーケンス $0 \to A \xrightarrow{i_1} A \oplus C \xrightarrow{p_2} C \to 0$ は正確です。 A4 (@def:modh-split) の [[split-exact-sequence|split-exact sequences]] は、A4 (@thm:modh-split) と同型の配列です。シーケンス $0 \to \mathbb{Z}/2 \to \mathbb{Z}/4 \to \mathbb{Z}/2 \to 0$ は、$\mathbb{Z}/4 \not\cong \mathbb{Z}/2 \oplus \mathbb{Z}/2$ なので分割されません。

このパッケージは、カーネルとイメージをリストすることによって、有限アーベル群間の一連のマップの正確性をテストします。

::: algorithm alg:abc-exact (有限アーベル群の系列の正確さ)
1. 連続するマップの各ペア $f_k \colon A_k \to A_{k + 1}$、$f_{k + 1} \colon A_{k + 1} \to A_{k + 2}$
2. | $I = \{f_k(x) : x \in A_k\}$ と $N = \{y \in A_{k + 1} : f_{k + 1}(y) = 0\}$ をさせます
3. | $I \ne N$の場合、falseを返します
4. trueを返す
:::

::: lean alg:abc-exact
:::

ステップ 2 では、$f_k$ を $A_k$ の $|A_k|$ 要素に適用し、$f_{k + 1}$ を $A_{k + 1}$ の $|A_{k + 1}|$ 要素に適用します。したがって、コストは行列の $O(|A_1| + \dots + |A_m|)$ 評価になります。短い正確なシーケンスには、$f_1$ モノラルと $f_m$ エピも必要で、メソッド `IsMono` と `IsEpi` でテストされます。ここがループです。

```go file=examples/F6/abelian/abelian.go region=exact
for k := 0; k+1 < len(fs); k++ {
    f, g := fs[k], fs[k+1]
    if !equalSets(f.Image(), g.Kernel()) { // im f = ker g in A_{k+1}
        return false
    }
}
```

## 厳密関手

[[additive-functor|additive functor]] はゼロ射をゼロ射に送信するため、$g f = 0$ を持つシーケンスを $F(g) F(f) = 0$ を持つシーケンスに送信します。正確性を保つ必要はありません。

::: definition def:abc-exact-functor (厳密関手)
$F \colon \mathcal{A} \to \mathcal{B}$ をアーベル圏間の加法関手とする。この場合、$\mathcal{A}$ の各短い厳密シーケンス $0 \to A \to B \to C \to 0$ に対してシーケンス $0 \to F(A) \to F(B) \to F(C)$ が正確である場合、$F$ は **左厳密関数** になります。 $F(A) \to F(B) \to F(C) \to 0$ がそのような各シーケンスに対して正確である場合、それは **正確な関数** です。左厳密および右厳密の場合、つまり短い正確なシーケンスを短い正確なシーケンスに送信する場合、これは **正確な関手** です。
:::

::: lean def:abc-exact-functor
:::

左厳密関手は、各厳密シーケンス $0 \to A \to B \to C$ を厳密シーケンスに送信します。確かに、$A \to B \to \operatorname{im}(B \to C) \to 0$ はショート正確で、$\operatorname{im}(B \to C) \to C$ はモノラルです。 $0 \to A \to B \to B/A \to 0$ のケースが示すように、左厳密関手は単型性を維持します。したがって、$F(\operatorname{im}) \to F(C)$ はモノラルで、$F(B) \to F(C)$ のカーネルは $F(A)$ です。したがって、関手はカーネルを保持するときとまったく同じままになります。二重の意味で、関手はコーカーネルを保持しているときは正確に正確です。

::: theorem thm:abc-hom-left-exact (ホムファンクターは正確なままです)
$\mathcal{A}$ をアーベル関数とし、$X$ をオブジェクトとします。 $0 \to A \xrightarrow{f} B \xrightarrow{g} C$ が正確であれば、
$$ 0 \to \operatorname{Hom}(X, A) \xrightarrow{f_\ast} \operatorname{Hom}(X, B) \xrightarrow{g_\ast} \operatorname{Hom}(X, C) $$
は、アーベル群の正確なシーケンスです ($f_\ast(h) = f h$)。 $A \xrightarrow{f} B \xrightarrow{g} C \to 0$ が正確な場合、$0 \to \operatorname{Hom}(C, X) \xrightarrow{g^\ast} \operatorname{Hom}(B, X) \xrightarrow{f^\ast} \operatorname{Hom}(A, X)$ も正確です。ここで、$g^\ast(h) = h g$ です。したがって、$\operatorname{Hom}(X, -) \colon \mathcal{A} \to \mathsf{Ab}$ と $\operatorname{Hom}(-, X) \colon \mathcal{A}^{\mathrm{op}} \to \mathsf{Ab}$ は正確なままになります。
:::

::: proof
マップ $f_\ast$ および $g_\ast$ は、双線形性による準同型写像です。 $f$ はモノラルなので、$f h = f h'$ は $h = h'$ を与え、したがって $f_\ast$ は単射です。 $g f = 0$、$g_\ast f_\ast = 0$ なので、$f_\ast$ のイメージは $g_\ast$ のカーネル内にあります。 $h \colon X \to B$を$g h = 0$にしましょう。射 $f$ は $g$ のカーネルであるため、一部の $u \colon X \to A$ および $h = f_\ast(u)$ については $h = f u$ になります。したがって、$g_\ast$ のカーネルは $f_\ast$ のイメージ内にあり、順序は正確です。

2 番目のステートメントは、アーベル カテゴリ $\mathcal{A}^{\mathrm{op}}$ の最初のステートメントであり、$C \to B \to A \to 0$ が $0 \to C \to B \to A$ および $\operatorname{Hom}_{\mathcal{A}^{\mathrm{op}}}(X, -) = \operatorname{Hom}_{\mathcal{A}}(-, X)$ に反転します。これが二元性原理（@thm:cat-duality）です。
:::

::: lean thm:abc-hom-left-exact
:::

その証明はカーネルの普遍的なプロパティであり、$\operatorname{Hom}(X, B)$ の要素で読み取られます。カーネルが制限であるため、これも @thm:lim-hom-preserves に従います。関手 $\operatorname{Hom}(X, -)$ は正確である必要はありません。 @fig:abc-left-exact は $\operatorname{Hom}(\mathbb{Z}/2, -)$ を短い正確なシーケンスに適用し、@exr:abc-hom-not-right-exact は詳細をチェックします。

::: figure fig:abc-left-exact {fig=f6-abc-left-exact width=0.9}
関手 $\operatorname{Hom}(\mathbb{Z}/2, -)$ は、左端では $0 \to \mathbb{Z} \to \mathbb{Z} \to \mathbb{Z}/2 \to 0$ の正確さを維持しますが、右端では維持しません。左: マップ $2$ とリダクション モッド $2$ を備えた短い正確なシーケンス $0 \to \mathbb{Z} \to \mathbb{Z} \to \mathbb{Z}/2 \to 0$。右: マップ $\mathbb{Z}/2 \to A$ は $2a = 0$ を持つ $A$ の要素 $a$ であるため、$\operatorname{Hom}(\mathbb{Z}/2, -)$ の下のイメージは $0 \to 0 \to 0 \to \mathbb{Z}/2 \to 0$ です。シーケンス $0 \to 0 \to 0 \to \mathbb{Z}/2$ は正確ですが、マップ $0 \to \mathbb{Z}/2$ はオンになっていません。プログラムは、$-50$ から $50$ までの整数の中から、$\mathbb{Z}$ の $2a = 0$ を持つ要素 $a$ と $\mathbb{Z}/2$ を見つけ、最後のマップの画像に $2$ 要素の $1$ があることを確認します。
:::

## 随伴性と正確性

::: proposition prop:abc-adjoint-exact (随伴は片側で正確です)
$F \colon \mathcal{A} \to \mathcal{B}$ と $G \colon \mathcal{B} \to \mathcal{A}$ を、$F \dashv G$ を持つアーベル圏間の加法関手とする。次に、$G$ は左完全、$F$ は右完全です。
:::

::: proof
関手 $G$ は [[right-adjoint|right adjoint]] であるため、すべての制限が維持されます (@thm:adj-preserves-limits)。 $g \colon B \to C$ のカーネルは、$g$、$0$、$G(0) = 0$ のイコライザーです。したがって、$G$ は、$g$ のカーネルを $G(g)$ のカーネルに送信します。 $0 \to A \to B \to C$ が正確であれば、$A \to B$ は $B \to C$ のカーネルです。したがって、$G(A) \to G(B)$ は $G(B) \to G(C)$ のカーネルであり、$0 \to G(A) \to G(B) \to G(C)$ は正確です。 $F$ のステートメントは二重であり、@exr:abc-prove-adjoint がそれを書き込みます。
:::

::: lean prop:abc-adjoint-exact
:::

3 つの例が続きます。

1. *テンソルとホム。* $\mathsf{Ab}$、$- \otimes B \dashv \operatorname{Hom}(B, -)$ (@exr:adj-kan) 上。したがって、@thm:abc-hom-left-exact にも示されているように、$- \otimes B$ は右完全一致、$\operatorname{Hom}(B, -)$ は左完全一致です。関手 $- \otimes \mathbb{Z}/2$ を $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ に適用すると、$\mathbb{Z}/2 \xrightarrow{0} \mathbb{Z}/2 \to \mathbb{Z}/2 \to 0$ が得られます。これは正確ですが、最初のマップは単射的ではないため、$- \otimes \mathbb{Z}/2$ は正確のままではありません。
2. *リダクション mod $2$。* $\mathsf{Ab}$ から $\mathsf{Vect}_{\mathbb{F}_2}$ への関手 $A \mapsto A/2A$ は包含に隣接したままになります。これは、$A$ から $2V = 0$ を含む群 $V$ への各準同型が $2A$ で消えるためです。したがって、それはまさに正確です。これは $- \otimes \mathbb{Z}/2$ と同形であり、最初のインスタンスはそれが完全に残されていないことを示しています。
3. *忘却スカラー。* 忘却関手 $U \colon \mathsf{Mod}_R \to \mathsf{Ab}$ には、左随伴 $A \mapsto R \otimes A$ と右随伴 $A \mapsto \operatorname{Hom}(R, A)$ があります。したがって、$U$ は左右両方とも正確であり、正確です。これは直接チェックと一致します。モジュールのカーネルとイメージはそのグループのものです。

アーベル圏の等価性は、左と右の随伴であるため、正確です。 @prop:eqv-ab-zmod の関手 $\mathsf{Ab} \to \mathsf{Mod}_{\mathbb{Z}}$ はインスタンスです。 @sec:abc-embedding の最後のリンク セクションでは、モジュールの名前が $P$ となっており、$\operatorname{Hom}(P, -)$ が正確です。

::: check chk:abc-exact
1. $0 \to \mathbb{Z}/3 \xrightarrow{4} \mathbb{Z}/12 \xrightarrow{1} \mathbb{Z}/4 \to 0$ は正確ですか?ここで、$4$ は $x \mapsto 4x$ を意味し、$1$ は削減モジュール $4$ を意味します。
2. $\operatorname{Hom}(\mathbb{Z}/3, -)$ を質問 1 のシーケンスに適用します。結果は右のとおりですか?
3. $\mathsf{Ab}$ の関手 $A \mapsto A \oplus A$ は正確ですか?
:::
