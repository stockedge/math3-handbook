---
title: 合流
---

用語には多くの冗長性があるため、多くのリダクションが存在する可能性があります。このセクションでは、選択によって最終結果が変わらないことを証明します。つまり、1 つの項の 2 つの縮小は常に共通の項に継続できるということです。これはチャーチとロッサーの定理 [@churchrosser1936] です。並列リダクションと項の完全な展開を使用する、Takashi [@takahashi1995] のバージョンを使用して、Tait と Martin-Löf の証明を行います。

## ダイヤモンドの性質

$\to$ をセット上の [[リレーション|バイナリ リレーション]] とし、$\twoheadrightarrow$ を @def:ulc-beta-eta のように、$\to$ の 0 個以上のステップのリレーションとします。

::: definition def:ulc-confluent (ダイヤモンドの性質と合流)
1. すべての $M$、$N_1$、および $N_2$ と $M \to N_1$ および $M \to N_2$ に対して、$N_1 \to P$ および $N_2 \to P$ を伴う $P$ が存在する場合、関係 $\to$ は **ダイヤモンド プロパティ** を持ちます。
2. $\twoheadrightarrow$ がダイヤモンド プロパティを持つ場合、関係 $\to$ は **合流** します。$M \twoheadrightarrow N_1$ と $M \twoheadrightarrow N_2$ の場合、一部の $P$ については $N_1 \twoheadrightarrow P$ と $N_2 \twoheadrightarrow P$ になります。
:::

::: lean def:ulc-confluent
:::

最も単純な計画は、$\to_\beta$ がダイヤモンドの性質を持っていることを証明することです。これは小さな理由で失敗します。$(\lambda x.x)y \to_\beta y$ と $y$ にはステップがないため、$(\lambda x.x)y$ からの 2 つの等しいステップを閉じることができません。次の計画は、ゼロ ステップを許可し、関係 "$M \to_\beta N$ または $M = N$" のダイヤモンド プロパティを証明することです。これも失敗しますが、それにはもっと良い理由があります。

::: proposition prop:ulc-diamond-fails (ダイヤモンド特性を持たない β ステップは最大 1 つです)
項 $M = (\lambda x.x x)((\lambda y.y)z)$ にはステップ $M \to_\beta (\lambda y.y)z((\lambda y.y)z)$ および $M \to_\beta (\lambda x.x x)z$ があり、これらの両方の項から最大 1 ステップで到達する項はありません。
:::

::: proof
ルートのステップは $(x x)[x := (\lambda y.y)z]$ を与え、引数内のステップは $(\lambda x.x x)z$ を与えます。 $(\lambda x.x x)z$ という用語には 1 つのリデックスがあり、その 1 ステップのリダクションは $z z$ だけです。 $(\lambda y.y)z((\lambda y.y)z)$ という用語には 2 つのリダクションがあり、その 1 ステップのリダクションは $z((\lambda y.y)z)$ と $(\lambda y.y)z z$ です。したがって、最初の項はそれ自体 ($z((\lambda y.y)z)$ および $(\lambda y.y)z z$) に最大 1 ステップで到達し、第 2 項はそれ自体と $z z$ に到達します。 2 つのセットには共通の用語がありません。
:::

::: lean prop:ulc-diamond-fails
:::

@fig:ulc-diamond は問題を示しています。ルートのステップでは redex $(\lambda y.y)z$ のコピーが 2 つ作成されているため、左側が右側の 1 ステップに追いつくには 2 ステップが必要です。 $(\lambda x.y)\,\Omega \to_\beta y$ のように、ステップで Redex を削除することもできます。その場合、反対側ではステップは必要ありません。

::: figure fig:ulc-diamond {fig=f7-ulc-diamond width=1.0}
左、ひし形のプロパティ: $M$ から指定された 2 つのステップは実線で、$P$ で交わる 2 つのステップは破線です。そう、@fig:ulc-openingの$(\lambda x.x x)((\lambda y.y)z)$という言葉です。その 2 つの 1 ステップ リダクトは $z z$ で一致しますが、ルートのステップが Redex $(\lambda y.y)z$ をコピーしているため、左側のリダクトには 2 つのステップが必要です。
:::

リレーションのダイヤモンド プロパティは、ダイヤモンドをタイリングすることによって、そのステップに順番に渡されます。

::: lemma lem:ulc-tiling (タイリング)
$\to$ がダイヤモンド プロパティを持つ場合、$\twoheadrightarrow$ はダイヤモンド プロパティを持つため、$\to$ は合流します。
:::

::: proof
$M$ からちょうど $n$ ステップで $N$ に到達したときに、$M \to^n N$ を書き込みます。まず、$n$ に対する [[帰納法による証明|帰納法]] によって証明します。$M \to N_1$ と $M \to^n N_2$ の場合、$N_1 \to^n P$ と $N_2 \to P$ を伴う $P$ が存在します。 $n = 0$ の場合は、$P = N_1$ を使用します。 $n + 1$の場合は$M \to^n N' \to N_2$とします。帰納法仮説により、$N_1 \to^n P'$ と $N' \to P'$ を組み合わせた $P'$ が得られます。ダイヤモンド プロパティを $N' \to P'$ および $N' \to N_2$ に適用すると、$P$ と $P' \to P$ および $N_2 \to P$ が得られます。つまり、$N_1 \to^{n+1} P$と$N_2 \to P$です。

ここで、$M \to^m N_1$ と $M \twoheadrightarrow N_2$ を実行し、$m$ を誘導します。 $m = 0$ の場合は、$P = N_2$ を使用します。 $m + 1$ の場合は、$M \to^m N' \to N_1$ とします。帰納法仮説により、$N' \twoheadrightarrow P'$ と $N_2 \twoheadrightarrow P'$ を組み合わせた $P'$ が得られます。最初の部分は、$N' \to N_1$ と $N' \twoheadrightarrow P'$ に適用され、$P' \to P$ と $N_1 \twoheadrightarrow P$ を組み合わせた $P$ になります。ということで$N_2 \twoheadrightarrow P' \to P$。
:::

::: lean lem:ulc-tiling
:::

タイリング補題は、$\to$ の代わりに 2 番目のリレーションでも機能します。ある関係 $\Rightarrow$ に対して $\to \subseteq \Rightarrow \subseteq \twoheadrightarrow$ の場合、$\Rightarrow$ の 0 個以上のステップは、$\to$ の 0 個以上のステップと同じです。したがって、$\Rightarrow$ がダイヤモンドの性質を持っている場合、$\to$ は合流します。計画は、β についてそのような関係 $\Rightarrow$ を見つけることです。

## 並列リダクション

並列ステップは、空のセットを含む、用語の任意のリデックス セットを一度に縮小します。

::: definition def:ulc-parallel (並列リダクション)
用語上の関係 $M \Rightarrow N$ は、これら 4 つのルールとの最も小さな関係です。

1. すべての変数 $x$ の $x \Rightarrow x$。
2. $M \Rightarrow M'$の場合は$\lambda x.M \Rightarrow \lambda x.M'$。
3. $M \Rightarrow M'$ と $N \Rightarrow N'$ の場合は、$M N \Rightarrow M' N'$。
4. $M \Rightarrow M'$ と $N \Rightarrow N'$ の場合は、$(\lambda x.M) N \Rightarrow M'[x := N']$。
:::

::: lean def:ulc-parallel
:::

$(\lambda x.M) N$ のルール 3 は redex を保持し、ルール 4 はそれを契約します。 $N$ と $M \Rightarrow N$ の項は、$M$ の並列リダクションです。したがって、$(\lambda x.x x)((\lambda y.y)z)$ という用語には、それ自体、$(\lambda y.y)z((\lambda y.y)z)$、$(\lambda x.x x)z$、$z z$ という 4 つの並列リダクトがあります。最後のステップでは、両方の redex を 1 つの並列ステップで縮小し、@prop:ulc-diamond-fails のギャップを埋めます。

::: lemma lem:ulc-parallel (並列リダクション)
1. すべての用語の $M \Rightarrow M$ $M$。
2. $M \to_\beta N$の場合は$M \Rightarrow N$。 $M \Rightarrow N$の場合は$M \twoheadrightarrow_\beta N$。
3. $M \Rightarrow M'$ と $N \Rightarrow N'$ の場合は、$M[x := N] \Rightarrow M'[x := N']$。
:::

::: proof
1. ルール 1、2、および 3 を使用して、$M$ のサイズに関する帰納法によって。
2. 最初のクレームでは、$M \to_\beta N$ ステップで帰納します。ルートのステップは、パート 1 の $M \Rightarrow M$ および $N \Rightarrow N$ を含むルール 4 です。用語内のステップはルール 2 または 3 で、変更されない部分はパート 1 です。 2 番目の主張については、$\Rightarrow$ のルールに基づいて帰納します。ルール 4 では、帰納法仮説により $M \twoheadrightarrow_\beta M'$ と $N \twoheadrightarrow_\beta N'$ が得られるため、$(\lambda x.M) N \twoheadrightarrow_\beta (\lambda x.M') N' \to_\beta M'[x := N']$ になります。他のルールも同様です。
3. $M \Rightarrow M'$ のルールに帰納法を適用し、ルール 4 の場合は置換補題 (@thm:ulc-substitution-lemma) を使用します。 @exr:ulc-triangle-proof は詳細を求めます。
:::

::: lean lem:ulc-parallel
:::

したがって、計画の必要に応じて、$\to_\beta \subseteq \Rightarrow \subseteq \twoheadrightarrow_\beta$。

## 完全な開発

用語の 1 つの並列縮小は特別です。つまり、そのすべての冗長化を縮小します。

::: definition def:ulc-development (完全な開発)
用語 $M$ の **完全な展開** $M^*$ は、$M$ の再帰によって定義されます。
$$ \begin{gathered} x^* = x, \qquad (\lambda x.M)^* = \lambda x.M^*, \\ ((\lambda x.M) N)^* = M^*[x := N^*], \\ (M N)^* = M^* N^* \text{ if } M \text{ is not a } \lambda\text{-abstraction}. \end{gathered} $$
:::

::: lean def:ulc-development
:::

ルール 4 と $M$、$M \Rightarrow M^*$ の帰納法による。パッケージの関数 `Develop` は、インデックス付きの項に関する 4 つの条項に続き、3 番目の条項には @alg:ulc-subst の関数 `Beta` が続きます。

```go file=examples/F7/ulc/develop.go region=develop
// Develop gives the complete development M* of m: it contracts every redex
// of m at once, from the inside out. x* = x, (λx.M)* = λx.M*,
// ((λx.M)N)* = M*[x := N*], and (MN)* = M* N* when M is not a λ.
func Develop(m *Term) *Term {
    switch m.Kind {
    case Lam:
        return &Term{Kind: Lam, Name: m.Name, Body: Develop(m.Body)}
    case App:
        if m.Fun.Kind == Lam {
            return Beta(Develop(m.Fun.Body), Develop(m.Arg))
        }
        return A(Develop(m.Fun), Develop(m.Arg))
    }
    return m
}

```

@fig:ulc-development は、$(\lambda x.x((\lambda y.y)x))((\lambda z.z)w)$ から @sec:ulc-beta-eta という用語の完全な展開を、内側から外側への 3 つのステップとして示しています。 `ExampleDevelop` は、$M^*$ と $M$ の並列リダクトを出力します。それぞれに、1 つの並列ステップで $M^*$ に到達するかどうかという質問に対する答えが含まれます。

```text
(λx.x((λy.y)x))((λz.z)w) * = ww redexes 3
  => (λx.x((λy.y)x))((λz.z)w) true
  => (λx.x((λy.y)x))w true
  => (λx.xx)((λz.z)w) true
  => (λx.xx)w true
  => (λz.z)w((λy.y)((λz.z)w)) true
  => w((λy.y)w) true
  => (λz.z)w((λz.z)w) true
  => ww true
```

この用語には 3 つのリデックスがあるため、契約するリデックスの最大 $2^3 = 8$ セットがあり、ここでは 8 つのセットにより 8 つの異なる用語が得られます。

::: figure fig:ulc-development {fig=f7-ulc-development width=1.0}
$M = (\lambda x.x((\lambda y.y)x))((\lambda z.z)w)$ の完全な開発。一度に 1 つの Redex を内側から外側へ。各矢印の上のラベルは、ステップが短縮するリデックスです。最初は関数内の $(\lambda y.y)x$、次に引数 $(\lambda z.z)w$、そしてルートのリデックスです。結果は$M^* = w w$です。
:::

::: theorem thm:ulc-triangle (三角形のプロパティ)
$M \Rightarrow N$の場合は$N \Rightarrow M^*$。
:::

::: proof
$M$ のサイズの帰納法により。

1. $M$ が変数の場合は、$N = M = M^*$。
2. $M = \lambda x.P$ の場合は、ルール 2 が λ 抽象化の唯一のルールであるため、$N = \lambda x.P'$ と $P \Rightarrow P'$ になります。帰納法仮説は $P' \Rightarrow P^*$ を与え、ルール 2 は $N \Rightarrow \lambda x.P^* = M^*$ を与えます。
3. $M = P Q$ および $P$ が λ 抽象化ではない場合、ルール 3 により、$N = P' Q'$ と $P \Rightarrow P'$ および $Q \Rightarrow Q'$ が計算されます。帰納仮説とルール 3 により、$N \Rightarrow P^* Q^* = M^*$ が得られます。
4. $M = (\lambda x.P) Q$ の場合は、$M^* = P^*[x := Q^*]$ となり、2 つのケースがあります。最後のルールがルール 3 の場合、$P \Rightarrow P'$ および $Q \Rightarrow Q'$ を含む $N = (\lambda x.P') Q'$、帰納仮説 $P' \Rightarrow P^*$ および $Q' \Rightarrow Q^*$ を含むルール 4 は、$N \Rightarrow P^*[x := Q^*]$ を与えます。最後のルールがルール 4 の場合、$P \Rightarrow P'$ および $Q \Rightarrow Q'$ を含む $N = P'[x := Q']$、および同じ帰納仮説を含む @lem:ulc-parallel のパート 3 は $N \Rightarrow P^*[x := Q^*]$ を与えます。
:::

::: lean thm:ulc-triangle
:::

@fig:ulc-triangle は三角形を描画し、4 つの並列リダクトを使用して 1 つの項に表示します。

::: figure fig:ulc-triangle {fig=f7-ulc-triangle width=1.0}
左、三角形のプロパティ: $M \Rightarrow N$ から $N \Rightarrow M^*$ に続くため、$M$ のすべての並列リダクションは、もう 1 つの並列ステップで $M^*$ と一致します。そうです、$(\lambda x.x x)((\lambda y.y)z)$ の 4 つの並列リダクトは、すべて 1 つの並列ステップで $M^* = z z$ に到達します。
:::

パッケージの関数 `TriangleCounterexample` は、自由変数が $\{ z \}$ 内にあり、閉じた項を含む最大 $8$ のサイズのすべての項で三角形プロパティをチェックします。関数 `ExampleTriangleCounterexample` は、サイズ $n$ ごとに、サイズ $n$ のそのような項の数、これまでにチェックされたペア $M \Rightarrow N$ の数、および失敗するペアがないかどうかを出力します。

```text
1 1 1 true
2 2 3 true
3 4 7 true
4 12 21 true
5 38 72 true
6 127 254 true
7 464 973 true
8 1763 3949 true
```

## チャーチとロッサーの定理

::: theorem thm:ulc-church-rosser (チャーチとロッサー)
関係 $\to_\beta$ は合流します。$M \twoheadrightarrow_\beta N_1$ と $M \twoheadrightarrow_\beta N_2$ の場合、$P$ と $N_1 \twoheadrightarrow_\beta P$ および $N_2 \twoheadrightarrow_\beta P$ という項が存在します。
:::

::: proof
$M \Rightarrow N_1$ と $M \Rightarrow N_2$ の場合、$N_1 \Rightarrow M^*$ と $N_2 \Rightarrow M^*$ by @thm:ulc-triangle となるため、$\Rightarrow$ はダイヤモンドのプロパティを持ちます。 @lem:ulc-parallel、$\to_\beta \subseteq \Rightarrow \subseteq \twoheadrightarrow_\beta$ により、$\Rightarrow$ の 0 個以上のステップは $\to_\beta$ の 0 個以上のステップと同じになります。 @lem:ulc-tilingにより、$\twoheadrightarrow_\beta$はダイヤモンドの特性を持ちます。
:::

::: lean thm:ulc-church-rosser
:::

この定理は、ボリュームの残りの部分で常に使用される結果をもたらします。

::: proposition prop:ulc-unique-normal-form (合流の結果)
1. $M$ と $N$ に共通のリダクションがある場合に限り、$M =_\beta N$: 一部の $P$ では $M \twoheadrightarrow_\beta P$ と $N \twoheadrightarrow_\beta P$。
2. 用語には最大でも 1 つの正規形があります。
3. 2 つの異なる正規形は β 等しくありません。特に $\lambda x.\lambda y.x \neq_\beta \lambda x.\lambda y.y$ なので、すべての項が β に等しいわけではありません。
:::

::: proof
1. 一般的なリダクションでは、$M =_\beta P =_\beta N$ が得られます。逆に、@exr:ulc-church-rosser-proof は、「共通の還元を持つ」という関係が [[等価-関係|等価関係]] であることを示し、推移性については @thm:ulc-church-rosser となります。 $\to_\beta$ が含まれているため、$=_\beta$ が含まれます。
2. $N_1$ と $N_2$ が $M$ の正規形である場合、それらは $P$ を @thm:ulc-church-rosser で削減するという共通の形式を持ちます。通常形式の項にはステップがないため、$N_1 = P = N_2$ となります。
3. $N_1 =_\beta N_2$ が正規形の場合、パート 1 は共通のリダクションを示し、パート 2 と同様に $N_1 = N_2$ になります。 $\lambda x.\lambda y.x$ および $\lambda x.\lambda y.y$ という用語は正規形であり、α に相当しません。
:::

::: lean prop:ulc-unique-normal-form
:::

パート 3 は微積分の一貫性です。方程式 $M =_\beta N$ はすべての方程式を証明するわけではありません。チャーチとロッサーは、この理由から彼らの定理 [@churchrosser1936] を証明しました。

## ηと合流

η と βη についても同じ疑問が生じます。 η の場合、η ステップはリデックスをコピーまたは削除しないため、証明は短くなります。

::: proposition prop:ulc-eta-confluent (ηはコンフルエントです)
$M \to_\eta N_1$ と $M \to_\eta N_2$ の場合は $N_1 = N_2$、または $N_1 \to_\eta P$ と $N_2 \to_\eta P$ を含む $P$ があります。つまり、$\to_\eta$は合流します。
:::

::: proof
最初のクレームは @exr:ulc-eta です。 「$M \to_\eta N$ または $M = N$」という関係がダイヤモンドの性質を持つことを示しています。この関係の 0 個以上のステップは、$\to_\eta$ の 0 個以上のステップと同じであるため、@lem:ulc-tiling は 2 番目の要求を与えます。
:::

::: lean prop:ulc-eta-confluent
:::

関係 $\to_{\beta\eta}$ も合流します。証明は、$\twoheadrightarrow_\beta$ と $\twoheadrightarrow_\eta$ が交換し、その後 2 つの合流関係に加わることを示しています。バレンドレグト [@barendregt1984, Chapter 3] を参照。したがって、項には最大でも 1 つの βη 正規形があり、一部の $P$ について $M \twoheadrightarrow_{\beta\eta} P$ および $N \twoheadrightarrow_{\beta\eta} P$ の場合に限り、$M =_{\beta\eta} N$ になります。

::: check chk:ulc-confluence
1. $(\lambda x.y)((\lambda z.z)w)$ の並列リダクトをリストし、その完全な展開を見つけます。
2. $\to_\eta$自体がダイヤモンドの性質を持っているのでしょうか？ $\lambda x.f x$を見てください。
3. @prop:ulc-unique-normal-form のパート 2 では、項には正規形が 1 つだけあると書かれていないのはなぜですか?
:::
