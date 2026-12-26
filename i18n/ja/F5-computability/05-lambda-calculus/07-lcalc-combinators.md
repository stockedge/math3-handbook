---
title: 「コンビネーター」
---

シェーンフィンケルは 1924 年に、境界変数は削除できる、つまり 2 つの固定項と適用だけで十分であることを示しました。

**コンビネータ**は閉じた λ 項です。そのうちの 3 人には次のような名前があります。
$$ \mathsf{I} = \lambda x.\, x, \qquad \mathsf{K} = \lambda x y.\, x, \qquad \mathsf{S} = \lambda x y z.\, x z (y z). $$ {#eq:lcalc-ski}
$\mathsf{K}$ は定数関数を作成し、$\mathsf{S}$ は 2 つの関数を同じ引数に適用し、最初の結果を 2 番目の結果に適用します。

*組み合わせロジック* は、アプリケーションによって項が $\mathsf{S}$、$\mathsf{K}$、および変数から構築され、$\lambda$ がなく、唯一のステップが次のような微積分です。
$$ \mathsf{K}\, a\, b \to a, \qquad \mathsf{S}\, a\, b\, c \to a c (b c), $$ {#eq:lcalc-weak}
用語のどこにでも適用されます。これは弱い還元です。置換や名前変更は必要ありません。 @eq:lcalc-ski によって λ 項として読み取られ、各弱いステップは 2 つまたは 3 つの β ステップになります。

::: theorem thm:lcalc-bracket (括弧の抽象化)
組み合わせ論理の項 $c$ と変数 $x$ に対して、$[x]\, c$ を次のように定義します。
$$ [x]\, x = \mathsf{S}\, \mathsf{K}\, \mathsf{K}, \qquad [x]\, c = \mathsf{K}\, c \ \text{ if } x \text{ does not occur in } c, \qquad [x]\, (c\, d) = \mathsf{S}\, ([x]\, c)\, ([x]\, d) \ \text{ otherwise}. $$
すると、$[x]\, c$ では $x$ は発生せず、$([x]\, c)\, a$ は $a$ の項ごとに弱いステップで $c[a/x]$ まで減少します。
:::

::: proof
$c$ の帰納法: $\mathsf{S}\, \mathsf{K}\, \mathsf{K}\, a \to \mathsf{K}\, a\, (\mathsf{K}\, a) \to a$、および $x$ が $c$ にない場合の $\mathsf{K}\, c\, a \to c = c[a/x]$。 $x$ を含む $c\, d$ の場合: $\mathsf{S}\, ([x]\, c)\, ([x]\, d)\, a \to ([x]\, c)\, a\, (([x]\, d)\, a)$、帰納法仮説により $c[a/x]\, d[a/x] = (c\, d)[a/x]$ に帰着します。
:::

::: lean thm:lcalc-bracket
:::

したがって、$[x]$ は $\lambda x$ の機能を実行し、λ 項は @alg:lcalc-ski によって内側から外側に変換されます。 λ 項として読むと、翻訳はオリジナル (@exr:lcalc-bracket-beta) と β に等しくなります。したがって、すべての λ 定義可能な関数は、アプリケーションによって $\mathsf{S}$ および $\mathsf{K}$ から構築された項によって定義されます。

::: algorithm alg:lcalc-ski (コンビネータに変換する)
入力: λ項 $M$。出力: 同じ自由変数を使用した組み合わせロジックの項。

1. $M$ が変数の場合、それを返します
2. $M = P N$ の場合、$N$ の翻訳に適用された $P$ の翻訳を返します。
3. $M = \lambda x.\, N$の場合、@thm:lcalc-bracketの3つのルールに従って順番に試行され、$N$を$c$に変換し、$[x]\, c$を返します。
:::

```go file=examples/F5/lambda/ski.go region=ski
// Bracket returns [x] c, a term with no x such that ([x] c) a reduces to
// c with a for x (thm:lcalc-bracket): [x] x = S K K, [x] c = K c when x
// does not occur in c, and [x] (c d) = S ([x] c) ([x] d).
func Bracket(x string, c *CL) *CL {
    switch {
    case c.Op == 'v' && c.Name == x:
        return CApp(CS, CK, CK)
    case !c.occurs(x):
        return CApp(CK, c)
    }
    return CApp(CS, Bracket(x, c.F), Bracket(x, c.A))
}
```

翻訳は書くのに短く、実行するのに時間がかかります。 $\mathsf{K}$ は $\mathsf{S}\, (\mathsf{K}\, \mathsf{K})\, (\mathsf{S}\, \mathsf{K}\, \mathsf{K})$ になり、$6$ の文字が付き、$c_2$ は $24$、$\mathsf{S}$ は $39$、$\mathsf{succ}$ は $45$ (@fig:lcalc-ski) になります。 4 番目のルール ($x$ が $c$ にない場合の $[x]\, (c\, x) = c$) は出力を短縮しますが、結果は η ルール $\lambda x.\, c x = c$ までのみ $M$ と等しくなります。

::: figure fig:lcalc-ski {fig=f5-lcalc-ski width=1.0}
左: $\mathsf{S}\, \mathsf{K}\, \mathsf{K}\, x$ は $2$ の弱いステップで $x$ に到達します。右: $c_2 = \lambda f x.\, f (f x)$ から $\mathsf{S}$ および $\mathsf{K}$ への変換のツリー (葉は $24$)。 $f$ と $x$ に適用すると、$21$ の左端の最も外側の弱いステップで $f (f x)$ に達します。
:::

弱還元はβ還元ではありません。$\mathsf{S}\, \mathsf{K}$ は弱正規形ですが、λ項としては $\lambda y z.\, z$ に還元されます。一部の関数型言語は、プログラムを $\mathsf{S}$ および $\mathsf{K}$ にコンパイルし、それらのグラフを縮小します。

::: check chk:lcalc-combinators
1. $[x]\, (y\, x)$ と $[x]\, (x\, y)$ を計算し、引数 $a$ でそれぞれをチェックします。
2. 弱いステップで$\mathsf{S}\, (\mathsf{K}\, a)\, (\mathsf{K}\, b)\, c$を減らします。
:::
