---
title: 「小さな核」
---

Go パッケージ `examples/F7/cic` は、ユニバース レベルの数値を使用して @def:cic-judgement の計算をチェックします。 `examples/F7/dept` の用語とパーサーを取得し、定数を追加し、厳密な肯定性のテストを使用する `examples/F7/indt` のパーサーで帰納的宣言を読み取ります。 Lean のカーネルと同様に、すべての引数を明示的に指定してリカーサーを書き込みます。 @fig:cic-kernel はデータの流れを示します。

::: figure fig:cic-kernel {fig=f7-cic-kernel width=1.0}
カーネルのデータフロー。宣言は解析され、@def:cic-inductive と照合されてチェックされ、その後、その型フォーマー、コンストラクター、およびリカーサーが環境に入ります。定義がチェックされ、その高さが入力されます。判定 $t : A$ は、弱いヘッド正規化と変換テストを呼び出す推論によってチェックされ、これらの両方が環境を読み取ります。
:::

::: algorithm alg:cic-kernel (微積分のカーネル)
入力: 整形式の環境 $\mathcal{E}$、コンテキスト $\Gamma$、および用語 $t$。出力: $t$ のタイプ、または失敗した最初のルールと各判定が出力されます。

1. $t = \mathrm{Sort}\,u$ の場合は、$\mathrm{Sort}\,(u+1)$ を返します。
2. $t$ が $\Gamma$ の変数の場合、その型を返します。 $t$ が $\mathcal{E}$ の定数の場合、その型を出力して返します。リカーサ $T.\mathrm{rec}.\{u\}$ は、動機を $\mathrm{Sort}\,u$ に持つ @def:cic-inductive の型を取得します。
3. $t = \Pi x{:}A.B$ の場合、$A$ のレベル $u$ と $B$ の $v$ を検索し、$x : A$ を追加して、$\mathrm{Sort}\,(\mathrm{imax}(u, v))$ を返します。
4. $t = \lambda x{:}A.b$ の場合、$A$ にソートがあることを確認し、$b$ の型 $B$ に $x : A$ を追加して推測し、$\Pi x{:}A.B$ を返します。
5. $t = f\,a$ の場合、$f$ の型を @alg:cic-whnf で $\Pi x{:}A.B$ に縮約し、$a$ の型 $A'$ を推測し、@alg:cic-defeq で $A' \equiv A$ をテストし、$B[x := a]$ を返します。

$t : A$ をチェックするには、$A$ にソートがあることを確認し、$t$ の型を推測し、それが $A$ と変換可能であることをテストします。宣言を追加するには、@def:cic-inductive の 5 つの条件を順番にテストします。定義 $c : A := d$ を追加するには、$d : A$ をチェックし、$d$ の定義の最大の高さより 1 つ大きい高さを $c$ に指定します。
:::

::: lean alg:cic-kernel
:::

ステップ 5 は、`kernel.go` の領域 `cic-infer-app` でカーネルが型を比較する唯一の場所です。

::: algorithm alg:cic-whnf (ウィークヘッド通常形)
入力: 用語 $t$。出力: 先頭がredexではない$t \twoheadrightarrow t'$を含む用語$t'$とステップのリスト。

1. $t$ を先頭の $h$ と引数 $a_1, \dots, a_n$ に分割します。
2. $h$ が λ 項で $n \ge 1$ の場合、β ステップを実行して 1 に進みます。
3. $h$ が定義の場合、δ ステップで展開して 1 に進みます。@alg:cic-defeq で使用される、先頭にδのないバリアントでは、このステップをスキップします。
4. $h$ が十分な引数を備えた $T.\mathrm{rec}$ である場合、大前提を弱頭正規形に置きます。すべての引数に適用される $T$ のコンストラクター $c_j$ の場合、@def:indt-recursor の ι ステップを実行して 1 に進みます。
5. それ以外の場合は、$t$ を返します。
:::

::: lean alg:cic-whnf
:::

::: algorithm alg:cic-defeq (Conversion with the steps printed) {lean="none: only the answer yes is proved correct; that the answer no means the terms are not convertible needs confluence, which is not yet in Lean"}
入力: 2 つの項 $a$ および $b$。出力: $a \equiv b$ かどうか、および使用されたステップのリスト。

1. $a$ と $b$ がバインドされた変数の名前と等しい場合は、yes を返します。
2. 両方を先頭にδのない弱い先頭正規形に置きます。
3. 両方の頭が定義されている場合は、高さの高い方を展開するか、高さが等しい場合は両方を展開します。ヘッドが同じ定義の場合は、まず引数を 1 つずつ比較し、失敗した場合のみ展開します。 1 つのヘッドのみが定義されている場合は、それを展開します。 2に進みます。
4. 部分を比較します。レベルによる 2 つのソート、ドメインと本体による 2 つの Π 型または 2 つの λ 項、先頭に同じ変数または定数を持つ 2 つのアプリケーションの引数による。一方がλ項 $\lambda x{:}A.c$ で、もう一方がそうでない項 $f$ の場合、$c$ と $f\,x$ を比較します。 ηです。それ以外の場合は「いいえ」と答えてください。
:::

より大きな高さを最初に展開するのは、Leanの遅延δリダクションです。 `double n` が `Nat.add n n` として定義されている `double 2 ≡ Nat.add 2 2` の場合、カーネルは `double` を展開し、1 つの β ステップを実行し、2 つの辺が等しくなります。ステップ `δ double, β` を出力しますが、`Nat.add` は展開しません。 `defeq.go` の領域 `cic-conv` の関数 `Conv` は、これらのステップを実行します。

この章の環境は、`Nat`、`Bool`、`Eq`、`List`、`Vec`、`TF`、@eq:cic-addおよび`double`の定義`Nat.add`を保持します。 `Nat` の場合、カーネルは次のように出力します。

```text
inductive Nat : Type
  constructor Nat.zero : Nat
  constructor Nat.succ : Nat → Nat
  recursor Nat.rec.{1} : Π(motive : Nat → Type). motive 0 → (Π(n : Nat). motive n → motive (Nat.succ n)) → Π(t : Nat). motive t
```

ここで、数字 $k$ は、`Nat.succ` を `Nat.zero` に $k$ 回適用したことを表します。暗黙の引数が明示され、`Type` の代わりに `Sort u` が使用されると、`Nat.rec` の型は、Lean 4.36.0 で `#print Nat.rec` が指定するものになり、2 つの ι ルールもリストされます。

::: proposition prop:cic-nat-add (変換により n + 0 = n)
この章の環境では、$\lambda (n : \mathrm{Nat}).\,\mathrm{Eq.refl}\,\mathrm{Nat}\,n : \Pi (n : \mathrm{Nat}).\,\mathrm{Eq}\,\mathrm{Nat}\,(\mathrm{Nat.add}\,n\,0)\,n$ となり、カーネルは以下のトレースでそれを受け入れます。カーネルは、$\mathrm{Nat.add}\,n\,0$ の代わりに $\mathrm{Nat.add}\,0\,n$ を使用して判定を拒否します。
:::

::: proof
カーネルは、最も内側の判断から順に出力します。

```text
      Eq.refl : Π(α : Type). Π(x : α). Eq α x x
      Nat : Type
    Eq.refl Nat : Π(x : Nat). Eq Nat x x
  Eq.refl Nat n : Eq Nat n n
λ(n : Nat). Eq.refl Nat n : Π(n : Nat). Eq Nat n n
Π(n : Nat). Eq Nat n n ≡ Π(n : Nat). Eq Nat (Nat.add n 0) n by δ Nat.add, β, β, ι Nat.rec
⊢ λ(n : Nat). Eq.refl Nat n : Π(n : Nat). Eq Nat (Nat.add n 0) n
```

各行は @def:cic-judgement のルールです: const 2 回、app 2 回、λ、そして最後に変換ルールがあり、$\mathrm{Nat.add}\,n\,0 \equiv n$ を正当化する手順が含まれています。 2 番目の判定では、推定された型は同じであり、変換テストは $n$ に対する $\mathrm{Nat.rec}\,(\lambda \_.\,\mathrm{Nat})\,0\,(\lambda (k\,\mathit{ih} : \mathrm{Nat}).\,\mathrm{Nat.succ}\,\mathit{ih})\,n$ に達します。 1 つ目は変数 $n$ を大前提とする再帰関数です。したがって、どちらも異なる頭部を持つ弱い頭部正規形であり、テストの答えは「いいえ」です。
:::

::: lean prop:cic-nat-add
:::

@fig:cic-trace はトレースをツリーとして描画します。 η がなければ、2 つの項は別個の正規形であるため、@thm:cic-confluence のパート 1 では変換できず、2 番目の判断は当てはまりません。カーネルはメッセージ `Π(n : Nat). Eq Nat n n ≢ Π(n : Nat). Eq Nat (Nat.add 0 n) n` を表示して停止します。この命題は帰納法によって依然として成立します。$\mathrm{Nat.rec}.\{0\}$ と `Eq.rec` を含む項がそれを証明し、カーネルは 65 行のトレースでそれを受け入れます。 Lean では、`example (n : Nat) : n + 0 = n := rfl` は受け入れられますが、`0 + n` と同じことは型の不一致により失敗します。

::: figure fig:cic-trace {fig=f7-cic-trace width=1.0}
$n + 0 = n$ 上のカーネルのトレース。判断のツリーは葉から順に読み取られます。2 つの定数、2 つのアプリケーション、および 1 つの λ です。ルートでは、変換ルールによって型が変更され、変換テストのステップ δ、β、β、ι が行われます。
:::

::: proposition prop:cic-kernel-sound (カーネルは健全です)
カーネルが環境 $\mathcal{E}$ の宣言を受け入れ、次に $t : A$ を受け入れる場合、$\mathcal{E}$ は整形式であり、$\mathcal{E}; \cdot \vdash t : A$ になります。
:::

::: proof
まず、@alg:cic-whnf が実行する各ステップは、$\to$ のステップです。 @alg:cic-defeq の各答え「はい」は、名前の境界までの平等性、$\to$ のステップ、部分の合同、または η から得られます。したがって、テストで「はい」と判定されるたびに $a \equiv b$ になります。次に、@alg:cic-kernel の呼び出しの帰納法により、$\Gamma$ の $t$ に対して返される型 $B$ は、$\mathcal{E}; \Gamma \vdash t : B$ を与えます。バインディング $x : A$ は $A$ がソートされた後にのみ追加されるため、生成されるコンテキストは適切に形成されています。ステップ 1 ～ 3 は、ソート、変数、定数、Π のルールです。ステップ 4 では、本体のタイプ $B$ はソートであるか、タイプの型指定によってソートされているため、$\Pi x{:}A.B$ にはソートがあり、λ のルールが適用されます。ステップ 5 では、$f$ のタイプは $\Pi x{:}A.B$ に変換され、$a$ のタイプは $A$ に変換されます。 Π型は主語削減によるソートがあり、変換ルールと適用ルールの２つを使うと$f\,a : B[x := a]$となります。 $t : A$ をチェックすると、変換ルールの使用が 1 つ追加され、最初に $A$ の種類が見つかります。環境の場合、各定義は入力前にチェックされます。各宣言は、前者とコンストラクターにソートがある場合、`indt.Positive` テストのように均一パラメーターで厳密な肯定性が維持される場合、およびレベルが条件 5 を満たす場合にのみ受け入れられるため、許容されます。
:::

::: lean prop:cic-kernel-sound
:::

逆は完全性です。カーネルは、成立するすべての判断を受け入れます。 @sec:cic-limits が示すように、各呼び出しが終了し、Leanの場合は失敗するように正規化する必要があります。

::: check chk:cic-kernel
1. カーネルは `double 2 ≡ 4` に対してどのステップを出力しますか?
2. 両方のヘッドが同じ定義である場合、カーネルは展開する前に引数を比較するのはなぜですか?
:::
