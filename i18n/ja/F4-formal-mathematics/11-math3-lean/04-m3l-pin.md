---
title: ピン
---

Lean と Mathlib は毎月変わります。現在コンパイルできる証明は、次のバージョンでは失敗する可能性があります。また、本に掲載されているステートメントは、読者のもとで変更されてはなりません。したがって、math3-lean とそれを含む本は、使用するバージョンを修正します。

## 3 つのファイルがバージョンを修正します

math3-lean のファイル `lean-toolchain` には、`leanprover/lean4:v4.36.0` という 1 行が含まれています。ツール `elan` はそれを読み取り、フォルダー内のそのバージョンの Lean を実行し、必要に応じて最初にそのバージョン ([@elan2026]) をダウンロードします。 `lakefile.toml` のブロック `[[require]]` は、タグ `v4.36.0` で Mathlib を要求します。 Lake が書き込むファイル `lake-manifest.json` には、Mathlib と Mathlib に必要な各パッケージの正確なコミットが保持されます。以下は、Mathlib のエントリの 4 行です。

```text
   "rev": "fc4f59e577feb1a4956671bc04ac18aaaf8cd842",
   "name": "mathlib",
   "manifestFile": "lake-manifest.json",
   "inputRev": "v4.36.0",
```

ハンドブックはLeanを構築しません。そのファイル `EDITION` には math3-lean の 1 つのコミットとそのバージョンの名前が付けられ、ハンドブックのフォルダー `lean/` にはそのコミットの `book.json` が保持されます。

```yaml
lean_repo: tamnd/math3-lean
lean_commit: 58fce46914a4e237680aecf00e44d60c7614a55e
lean_tag: v0.2.8
mathlib_tag: v4.36.0
lean_toolchain: leanprover/lean4:v4.36.0
```

::: definition def:m3l-toolchain-pin (Toolchain pin) {lean="none: a set of version numbers in files, not a Lean object"}
Lean プロジェクトの **ツールチェーン ピン** は、Lean の 1 つのバージョンと、プロジェクトが使用する各パッケージの 1 つのコミットの選択であり、プロジェクトのファイルに書き込まれます。これを使用すると、プロジェクトの 1 つのコミットの各チェックアウトが同じバージョンでビルドされます。この本のエディションのピンは、`EDITION` の math3-lean のコミットと、そのコミットにおける math3-lean のピンです。
:::

ハンドブックのツール `mhb check` は、`EDITION` と `lean/book.json` のフィールド `commit`、`toolchain`、および `mathlib` を比較し、それらが異なる場合に失敗します。

## 毎月のバンプ

Lean はほぼ毎月リリースを行っています。2026 年 10 月 12 日に v4.35.0、2026 年 11 月 16 日に v4.36.0、2026 年 12 月 14 日に v4.37.0 [@leanreleases2026]。 Mathlib はリリースごとに同じ名前のタグを作成します。このプロジェクトのルールは、ピンが 2 リリース以上遅れてはいけないということです。この記事の執筆時点では、リリースが 1 つ遅れています。

math3-lean では、バンプはそれ自体のプル リクエストです。 `lean-toolchain` と `lakefile.toml` のタグを変更し、`lake update` を実行して新しいマニフェストを書き込み、`lake exe cache get` を実行してコンパイルされた Mathlib をフェッチし、次に `scripts/ci.sh` を実行します。すべてのチェックに合格すると、math3-lean の新しいタグが続きます。ハンドブックの 2 番目のプル リクエストは、`EDITION` を移動し、新しい `book.json` をコピーし、`mhb check` を渡します。

## なんというバンプが壊れるのか

ほとんどのブレークは、名前が変更された補題から来ています。 Mathlib が補題の名前を変更すると、古い名前が非推奨のエイリアスとしてしばらく保持されます。このエイリアスは、新しいエイリアスを指し、名前変更の日付 [@mathlibstyle2026] を保持する 2 番目の名前です。たとえば、Mathlib は 2026 年 7 月 9 日に `Nat.infinite_setOf_prime` から `Nat.infinite_setOfPred_prime` に名前を変更しました。

```text
@[deprecated (since := "2026-07-09")] alias infinite_setOf_prime := infinite_setOfPred_prime
```

古い名前を使用した証明は引き続きコンパイルされ、警告が表示されます。

```text
warning: `Nat.infinite_setOf_prime` has been deprecated: Use `Nat.infinite_setOfPred_prime` instead
```

`--wfail` では、警告によりビルドが失敗するため、名前変更後の最初のバンプで非推奨が表示されます。修正するには、新しい名前を使用します。

```lean
example : {p | Nat.Prime p}.Infinite :=
  Nat.infinite_setOfPred_prime
```

Mathlib のスタイル ガイドでは、エイリアスは 6 か月後に削除できます。警告をスキップしたプロジェクトでは、エラーが発生します。古い名前は不明な定数であり、エラーによって新しい名前は付けられなくなります。 @fig:m3l-pin-bump は 3 つの段階を示します。これが、2 回のリリースのルールの理由の 1 つです。

::: figure fig:m3l-pin-bump {fig=f4-m3l-pin-bump width=1.0}
Mathlib のバージョン間で名前が変更された補題。名前変更前の古い名前が補題です。その後、古い名前は非推奨のエイリアスになります。証明は警告付きでコンパイルされ、`--wfail` はビルドを停止します。エイリアスが削除されると証明は失敗します。青緑色の修正は、名前変更後の各段階で機能します。
:::

その他の中断はまれです。`simp` などの戦術では、変更された補題セットが使用されたり、インスタンスが移動したり、証明が遅くなったりします。

::: check chk:m3l-pin
1. どのファイルが `elan` にどのLeanを実行するかを指示し、どのファイルが Mathlib のコミットを保持しますか?
2. 証明では、Mathlib が 3 月 1 日に廃止された補題を使用します。 Mathlib は古い名前をいつから削除できますか?
3. 非推奨の名前がまだ機能しているにもかかわらず、プロジェクトが `--wfail` でビルドされるのはなぜですか?
:::
