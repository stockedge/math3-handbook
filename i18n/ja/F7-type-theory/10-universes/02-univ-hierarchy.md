---
title: 「階層」
---

宇宙の塔は 2 つの方法で構築でき、それぞれの方法でタイプが単独で塔に登れる場合と登れない場合があります。このセクションでは、Coq、Agda、および Lean の選択肢を示し、Lean が累積性を持たずに型を上のレベルに移動する方法を示します。

## 型およびコードとしての宇宙

*ラッセル流*のユニバースでは、ユニバースの用語はタイプです。 $A : \mathrm{Type}$ から、一度に $x : A$ を書くことができ、Π タイプのルールは次のようになります: $x : A$ の下に $A : \mathrm{Type}$ と $B : \mathrm{Type}$ がある場合は、$\Pi x{:}A.\,B : \mathrm{Type}$。純粋な型システムの一種はこの種のユニバースであり、Leanのユニバースも同様です。

*タルスキー* のユニバースでは、ユニバース $V$ の用語はコードであり、ファミリー $\mathrm{El} : V \to \mathrm{Type}$ は各コードをその名前のタイプに変換します。ユニバースにはコード $\hat{\mathbb{N}}$ と $\mathrm{El}\,\hat{\mathbb{N}} = \mathbb{N}$、および $a : V$ と $b : \mathrm{El}\,a \to V$ ごとにコード $\hat{\Pi}\,a\,b$ があり、
$$ \mathrm{El}\,(\hat{\Pi}\,a\,b) = \Pi x{:}\mathrm{El}\,a.\,\mathrm{El}\,(b\,x). $$
マーティン＝レフフは、彼の後の世界をこのスタイルで述べました。 Tarski のような宇宙は、再帰ファミリー $\mathrm{El}$ を持つ帰納型のコードであるため、新しい並べ替えを行わずに型理論内に構築できます。 @sec:univ-girard-paradox はこのスタイルを使用して、Lean内部のジラールのパラドックスを述べています。タイプ $V$ と `Type` の各タイプのコードは、`False` になります。

## 累積ユニバース

::: definition def:univ-cumulative (累積宇宙)
宇宙の各タイプがその上のすべての宇宙のタイプでもある場合、宇宙の塔 $U_0 : U_1 : U_2 : \cdots$ は **累積宇宙** 階層です。$\Gamma \vdash A : U_i$ と $i \le j$ から、$\Gamma \vdash A : U_j$ と結論付けることができます。
:::

::: lean def:univ-cumulative
:::

累積性では、項には多くのタイプがあり、あるレベル以降の各ユニバースに 1 つずつ存在する可能性があります。 Coq には累積ユニバースがあります。`Type@{i}` の型は、$i \le j$ の `Type@{j}` の型であり、変換ルールはサブタイプのルールになります。 Lean は累積的ではなく、Agda もデフォルトでは累積的ではありません。Leanでは、定義上の等価性まで各用語に 1 つのタイプがあるため、`ℕ : Type 1` ではなく `ℕ : Type` になります。

累積性のないタワーには、タイプを上に移動する方法が必要です。 Agda の標準ライブラリにはレコード タイプ `Lift` があり、Lean にはタイプとして `ULift` 、命題として `PLift` があります。 @fig:univ-cumulative は 2 つのタワーを並べて設置します。

::: figure fig:univ-cumulative {fig=f7-univ-cumulative width=1.0}
宇宙の2つの塔。左側は累積タワーです。各ユニバースにはその下にあるタワーが含まれているため、最小のユニバースで一度描画された `ℕ` は、`Type 1` と `Type 2` にも含まれます。右側はLeanの塔です。各タイプには 1 つのユニバースがあり、`ULift.{1} ℕ` は `Type 1` の新しいタイプで、`ULift.up` と `ULift.down` によって `ℕ` に結合されました。
:::

## 無駄のないリフティング

`ULift` は 1 つのフィールドを持つ構造体です。コア ライブラリ内の宣言は次のようになります (ここでは `MyULift` という名前です)。

```lean
structure MyULift.{r, s} (α : Type s) : Type (max s r) where
  up ::
  down : α
```

したがって、`ULift.{r} α` は `α` の項を保持し、その宇宙は `α` の宇宙とレベル `r` のうちの大きい方です。 `PLift` は、`PLift : Sort u → Type u` と同様にすべての並べ替えに対して同じことを行うため、命題を `Type` のタイプに変換します。

::: proposition prop:univ-ulift (タイプを持ち上げる)
`α : Type u` と `v` をレベルとします。次に、`ULift.{v} α : Type (max u v)`、およびマップ `ULift.up` と `ULift.down` は、定義上の等価性まで相互逆になります。つまり、`a : α` ごとに `(ULift.up a).down ≡ a`、`x : ULift.{v} α` ごとに `ULift.up x.down ≡ x` になります。同じことが、`PLift` と `α : Sort u` および `Type u` の結果にも当てはまります。
:::

::: proof
各フィールドのユニバースを境界付ける各ユニバースで構造体を宣言できます。フィールド `down : α` は `Type u` および $u \le \max\,u\,v$ に存在するため、宣言されたユニバース `Type (max u v)` は有効です。射影 `down` は、ケース `fun a => a` を持つ動機 `fun _ => α` のリカーサーです。その ι ルール (@def:indt-recursor) により、`(ULift.up a).down ≡ a` が得られます。 2 番目の方程式については、Leanには構造に対する η ルールがあります。つまり、構造タイプの項 `x` は、その射影に適用されるコンストラクター (`ULift.up x.down`) と定義上等しいです。 `PLift` の証明は、`PLift.up` と `PLift.down` でも同じです。
:::

::: lean prop:univ-ulift
:::

Mathlib では、命題を同値 `Equiv.ulift` および `Equiv.plift` として記述します。 Lean は、累積システムでは何も挿入されない場所に、`ULift.up` と `ULift.down` を挿入するようにユーザーに要求します。その代わり、各用語の型は一意であり、変換チェックではサブタイプを必要としません。

::: check chk:univ-hierarchy
1. `ULift.{3} Bool`の世界とは何ですか？
2. `PLift (1 = 1)` は `Type` の命題ですか、それともタイプですか?
:::
