---
title: 戦略
---

戦略は次のステップのリデックスを選択します。 @thm:ulc-church-rosser までに、正常な形式に到達する 2 つの戦略は同じものに到達しますが、一方の戦略が正常な形式に到達している間に、もう一方の戦略が永遠に実行される可能性があります。このセクションでは、2 つの主要な戦略を比較します。

## 通常順序と適用順序

用語の再記述は、`Redexes` のように、最初の記号の位置によって左から右に並べられます。 redex は、他の redex が含まれていない場合は最も外側にあり、他の redex が含まれていない場合は最も内側にあります。

::: algorithm alg:ulc-reduce (通常順序と適用順序)
入力: 項 $M$、戦略、およびステップ数のバインド $n$。出力: リダクションの項、および最後の項が正規形であるかどうか。

1. $M$ に redex がない場合は停止します。$M$ は通常の形式です。
2. 通常の順序では、一番左の Redex を選択します。別のリデックスを含むリデックスがその左側から始まるため、これは最も外側になります。適用順序で、左端の最も内側の Redex を選択します。
3. $n$ の手順が完了していない限り、選択した Redex を契約し、新しい条件で手順 1 に進みます。
:::

::: lean alg:ulc-reduce
:::

```go file=examples/F7/ulc/reduce.go region=reduce
// Reduce runs the strategy on m for at most limit steps. It gives the terms
// of the reduction, m first, and says whether the last one is in normal form.
func Reduce(s Strategy, m *Term, limit int) ([]*Term, bool) {
    trace := []*Term{m}
    for len(trace) <= limit {
        p, ok := Choose(s, m)
        if !ok {
            return trace, true
        }
        m = Contract(m, p)
        trace = append(trace, m)
    }
    return trace, Normal(m)
}

```

`ExampleReduce` は、@fig:ulc-opening の期間で 2 つの戦略を実行します。通常の順序では、最初にルートで redex を縮小し、引数をコピーするため、3 つの手順が必要です。適用順序は最初に引数を減らすため、次の 2 つが必要です。

```text
0  (λx.xx)((λy.y)z)
1  (λy.y)z((λy.y)z)
2  z((λy.y)z)
3  zz
normal: true
0  (λx.xx)((λy.y)z)
1  (λx.xx)z
2  zz
normal: true
```

しかし、適用的秩序は、通常の秩序が停止する場所でも永遠に実行される可能性があります。 $(\lambda x.y)\,\Omega$ では、左端の redex が用語全体で、左端の最も内側の redex が $\Omega$ です。したがって、`ExampleReduce_strategies` は、最大 3 つのステップで次のようになります。

```text
0  (λx.y)((λx.xx)(λx.xx))
1  y
normal: true
0  (λx.y)((λx.xx)(λx.xx))
1  (λx.y)((λx.xx)(λx.xx))
2  (λx.y)((λx.xx)(λx.xx))
3  (λx.y)((λx.xx)(λx.xx))
normal: false
```

@fig:ulc-strategies は、縮小グラフで両方の例を描画します。

::: figure fig:ulc-strategies {fig=f7-ulc-strategies width=1.0}
2 つの削減グラフにおける 2 つの戦略。左、$(\lambda x.x x)((\lambda y.y)z)$ のグラフ: 通常の注文では $z z$ (実線) まで 3 ステップかかり、適用注文では 2 ステップかかります (破線)。そうです、$(\lambda x.y)\,\Omega$: 通常の注文は 1 ステップで $y$ に到達しますが、適用注文は $(\lambda x.y)\,\Omega$ のループに永遠に留まります。
:::

適用順序は、関数が削除する引数を削減するため、$(\lambda x.y)\,\Omega$ では失敗します。通常の順序ではこれは行われません。左側の Redex が削除またはコピーできない場合にのみ Redex を契約します。これが次の定理の考え方です。

::: theorem thm:ulc-normalization (Normalization) {lean="none: the proof needs the standardization theorem, which is long and not yet in Lean"}
$M$ が正規形 $N$ である場合、正規順序での $M$ の縮小は有限であり、$N$ で終了します。
:::

ここではこの定理を証明しません。通常の証明は、Curry [@curry1958] の標準化定理を介して行われます。 $M \twoheadrightarrow_\beta N$ の場合、左から右に機能する $M$ から $N$ への削減があることがわかります。これは、各ステップの後、以降のステップは、そのステップの Redex の左側にある Redex のコピーを縮小しないことを意味します。高橋は並列還元 [@takahashi1995] を使用して両方の定理の短い証明を与え、Barendregt は古典的な証明 [@barendregt1984, Chapters 11 and 13] を与えます。

## 二十期

`ExampleReduce_twenty` は、最大 $50$ ステップで、両方の戦略を 20 タームで実行します。この表には、通常の順序 (NO) と適用順序 (AO) のステップ数が示されています。$50$ ステップ内に正規形がない場合はダッシュを付けて、正規形を示します。ここでは、$B = \lambda x.\lambda y.\lambda z.x(y z)$ と $Y = \lambda f.(\lambda x.f(x x))(\lambda x.f(x x))$、@sec:ulc-beta-eta と同様に、$I$、$K$、$S$ です。

| |用語 |いいえ |あお |標準形 |
|---|-----------|---|---|-----------|
| 1 | $(\lambda x.x x)((\lambda y.y)z)$ | 3 | 2 | $z z$ |
| 2 | $(\lambda x.x((\lambda y.y)x))((\lambda z.z)w)$ | 4 | 3 | $w w$ |
| 3 | $(\lambda x.y)\,\Omega$ | 1 | - | $y$ |
| 4 | $\Omega$ | - | - | - |
| 5 | $S K K$ | 4 | 4 | $\lambda z.z$ |
| 6 | $K I \Omega$ | 2 | - | $\lambda x.x$ |
| 7 | $(\lambda x.\lambda y.x)a b$ | 2 | 2 | $a$ |
| 8 | $\lambda x.(\lambda y.y)x$ | 1 | 1 | $\lambda x.x$ |
| 9 | $(\lambda f.\lambda x.f(f x))(\lambda f.\lambda x.f(f x))$ | 6 | 5 | $\lambda x.\lambda x'.x(x(x(x x')))$ |
| 10 | $(\lambda x.x x x)(\lambda x.x x x)$ | - | - | - |
| 11 | $\lambda z.(\lambda x.\lambda y.x)z$ | 1 | 1 | $\lambda z.\lambda y.z$ |
| 12 | $(\lambda x.\lambda y.x y)y$ | 1 | 1 | $\lambda y'.y y'$ |
| 13 | $(\lambda x.x x)(\lambda y.(\lambda z.z)y)$ | 4 | 3 | $\lambda y.y$ |
| 14 | $S I I a$ | 5 | 5 | $a a$ |
| 15 | $B f g x$ | 3 | 3 | $f(g x)$ |
| 16 | $Y f$ | - | - | - |
| 17 | $(\lambda x.\lambda y.y x)a(\lambda z.z)$ | 3 | 3 | $a$ |
| 18 | $(\lambda x.\lambda y.y)\,\Omega$ | 1 | - | $\lambda y.y$ |
| 19 | $(\lambda n.\lambda f.\lambda x.f(n f x))(\lambda f.\lambda x.f x)$ | 3 | 3 | $\lambda f.\lambda x.f(f x)$ |
| 20 | $(\lambda x.x x)(\lambda x.\lambda y.y)$ | 2 | 2 | $\lambda y.y$ |

表には 3 つのパターンが示されています。 @prop:ulc-unique-normal-form が言うように、両方の戦略が停止すると、同じ通常の形式になります。 @thm:ulc-normalization が言うように、適用順序が停止すると通常の順序も停止します。まだ削減されていない引数をコピーするため、さらに多くのステップ (行 1、2、9、13) が必要になる可能性があります。そして、行 3、6、および 18 では、関数が削除した引数に対して適用順序が永久に実行されます。行 12 は名前変更を示しています。引数の空き $y$ は $\lambda y$ の下に置かれるため、置換によってバインドされた変数の名前が $y'$ に変更されます。 @exr:ulc-twenty は、これらのカウントの一部を手動で要求します。

## プログラミング言語における戦略

プログラミング言語は戦略を修正しますが、$\lambda$ では削減されません。関数は値であり、その本体は関数が呼び出されたときにのみ実行されます。値による呼び出しは、適用順序と同様に、呼び出しの前に引数を値に減らします。ほとんどの言語はこのように動作し、Lean がコンパイルするコードも同様です。名前による呼び出しでは、通常の順序と同様に、引数が削減されずに渡されます。

Lean のカーネルとその戦術により、用語も短縮されます。項が λ 抽象化である場合、または変数 $x$ および $n \ge 0$ を含む $x M_1 \dots M_n$ 形式である場合、項は弱頭部正規形になります。 Lean の関数 `whnf` はそのような項で停止し、λ 内や引数内での縮小は行いません。コマンド `#reduce` は完全正規形に変換されます。

```lean
import Lean
#reduce fun (f : Nat → Nat) (x : Nat) => (fun (g : Nat → Nat) => g (g x)) f

open Lean Elab Term Meta in
#eval show TermElabM Unit from do
  let e ← elabTerm (← `(fun (f : Nat → Nat) => (fun (g : Nat → Nat) (x : Nat) => g (g x)) f)) none
  let e ← instantiateMVars e
  logInfo m!"whnf: {← whnf e}"
  logInfo m!"reduce: {← reduce e}"
  let a ← elabTerm (← `((fun (g : Nat → Nat) (x : Nat) => g (g x)) (fun n => n + 1))) none
  let a ← instantiateMVars a
  logInfo m!"whnf: {← whnf a}"
```

```text
fun f x => f (f x)
whnf: fun f => (fun g x => g (g x)) f
reduce: fun f x => f (f x)
whnf: fun x => (fun n => n + 1) ((fun n => n + 1) x)
```

最初の `whnf` は、この用語がすでに λ 抽象化であるため、何も変更しません。 2 番目のものは、先頭の redex を縮小し、λ 抽象化を取得して、内部に 2 つの redex を残したまま停止します。

::: check chk:ulc-strategies
1. $K I \Omega$ を通常の順序で削減し、適用順序が何をするかを言います。
2. 通常の順序の 4 つのステップを $(\lambda x.x((\lambda y.y)x))((\lambda z.z)w)$ に書き込みます。
3. $\lambda x.(\lambda y.y)x$は頭が弱い通常形態ですか？ $(\lambda y.y)(\lambda x.x)$ですか？
:::
